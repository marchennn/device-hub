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

// vehicleControlExchange is a topic exchange owned by BE (declare arguments
// must match theirs exactly or RabbitMQ rejects with PRECONDITION_FAILED).
// Like starterTriggerExchange, each instance binds its own anonymous queue so
// every instance sees the trigger and only the one holding the vehicle's
// live connection acts on it (via registry.Trigger). The message is only a
// trigger: the DB (vehicle_control_statuses) is the source of truth, and the
// poller / reconnect check cover any trigger that is missed.
const (
	vehicleControlExchange = "vehicle.control"
	geofenceRoutingKey     = "vehicle.control.geofence"
)

var logGeofenceConsumer *slog.Logger = logger.GetLogger("service geofence consumer")

type GeofenceTriggerMessage struct {
	VehicleID uint32 `json:"vehicle_id"`
}

// StartGeofenceConsumer launches the long-running RabbitMQ consumer in its
// own goroutine. Call once at startup, after connection.GetMessageBroker().Connect().
func StartGeofenceConsumer() {
	go func() {
		for {
			if err := consumeGeofenceTriggers(); err != nil {
				logGeofenceConsumer.Warn(fmt.Sprintf("consumer stopped, retrying in 5s: %s", err))
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

func consumeGeofenceTriggers() error {
	mb := connection.GetMessageBroker()
	if mb.Connection == nil {
		return errors.New("message broker not connected")
	}
	ch, err := mb.Connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(vehicleControlExchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	// Anonymous, auto-delete, exclusive: one ephemeral queue per instance.
	q, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		return err
	}
	if err := ch.QueueBind(q.Name, geofenceRoutingKey, vehicleControlExchange, false, nil); err != nil {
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

	logGeofenceConsumer.Info("geofence trigger consumer started")
	for {
		select {
		case d, ok := <-msgs:
			if !ok {
				return errors.New("delivery channel closed")
			}
			handleGeofenceTrigger(d)
		case err := <-closeNotify:
			return fmt.Errorf("channel closed: %v", err)
		}
	}
}

func handleGeofenceTrigger(d amqp091.Delivery) {
	var msg GeofenceTriggerMessage
	if err := json.Unmarshal(d.Body, &msg); err != nil || msg.VehicleID == 0 {
		logGeofenceConsumer.Warn(fmt.Sprintf("invalid trigger payload, discarding: %v", err))
		_ = d.Nack(false, false)
		return
	}

	if registry.Trigger(msg.VehicleID) {
		logGeofenceConsumer.Info(fmt.Sprintf("vehicle %d is connected on this instance, triggered geofence delivery", msg.VehicleID))
	} else {
		logGeofenceConsumer.Info(fmt.Sprintf("vehicle %d not connected on this instance, left for reconnect/idle pickup", msg.VehicleID))
	}
	_ = d.Ack(false)
}
