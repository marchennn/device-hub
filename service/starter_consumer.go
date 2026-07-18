package service

import (
	"device_hub_service/connection"
	"device_hub_service/registry"
	"device_hub_service/util/logger"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// starterTriggerExchange is a fanout exchange: every instance of this
// service binds its own anonymous queue to it, so a trigger for a vehicle
// reaches every instance and each one locally checks whether it holds that
// vehicle's live connection (via registry.Trigger). This is what makes
// delivery routing work without any instance needing to know where a given
// vehicle is connected.
const starterTriggerExchange = "vehicle.starter.trigger"

var logStarterConsumer *slog.Logger = logger.GetLogger("service starter consumer")

type StarterTriggerMessage struct {
	VehicleID uint32 `json:"vehicle_id"`
}

// StartStarterConsumer launches the long-running RabbitMQ consumer in its
// own goroutine. Call once at startup, after connection.GetMessageBroker().Connect().
func StartStarterConsumer() {
	go func() {
		for {
			if err := consumeStarterTriggers(); err != nil {
				logStarterConsumer.Warn(fmt.Sprintf("consumer stopped, retrying in 5s: %s", err))
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

func consumeStarterTriggers() error {
	mb := connection.GetMessageBroker()
	if mb.Connection == nil {
		return errors.New("message broker not connected")
	}
	ch, err := mb.Connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(starterTriggerExchange, "fanout", true, false, false, false, nil); err != nil {
		return err
	}
	// Anonymous, auto-delete, exclusive: one ephemeral queue per instance,
	// never shared across instances.
	q, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		return err
	}
	if err := ch.QueueBind(q.Name, "", starterTriggerExchange, false, nil); err != nil {
		return err
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	closeNotify := ch.NotifyClose(make(chan *amqp091.Error, 1))

	logStarterConsumer.Info("starter trigger consumer started")
	for {
		select {
		case d, ok := <-msgs:
			if !ok {
				return errors.New("delivery channel closed")
			}
			handleStarterTrigger(d)
		case err := <-closeNotify:
			return fmt.Errorf("channel closed: %v", err)
		}
	}
}

func handleStarterTrigger(d amqp091.Delivery) {
	var msg StarterTriggerMessage
	if err := json.Unmarshal(d.Body, &msg); err != nil {
		logStarterConsumer.Warn(fmt.Sprintf("invalid trigger payload, discarding: %s", err))
		_ = d.Nack(false, false)
		return
	}

	if registry.Trigger(msg.VehicleID) {
		logStarterConsumer.Info(fmt.Sprintf("vehicle %d is connected on this instance, triggered immediate delivery", msg.VehicleID))
	} else {
		logStarterConsumer.Info(fmt.Sprintf("vehicle %d not connected on this instance, left for reconnect/idle pickup", msg.VehicleID))
	}
	_ = d.Ack(false)
}
