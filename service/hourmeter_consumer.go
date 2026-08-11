package service

import (
	"device_hub_service/connection"
	"device_hub_service/util/logger"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// hourMeterCorrectionExchange/Queue carry manual hourmeter corrections made
// from the front end (BE writes the new value to the DB, then publishes
// here). Unlike starterTriggerExchange this is NOT fanned out to every
// instance: the DB is the single source of truth and Redis is just a cache
// of it, so the correction only needs to be applied once, by whichever
// instance's consumer picks the message up. Hence a durable, shared queue
// (competing consumers) instead of one anonymous queue per instance.
const (
	hourMeterCorrectionExchange = "vehicle.hourmeter.correction"
	hourMeterCorrectionQueue    = "vehicle.hourmeter.correction"
)

var logHourMeterConsumer *slog.Logger = logger.GetLogger("service hourmeter consumer")

type HourMeterCorrectionMessage struct {
	VehicleID uint32 `json:"vehicle_id"`
}

// StartHourMeterConsumer launches the long-running RabbitMQ consumer in its
// own goroutine. Call once at startup, after connection.GetMessageBroker().Connect().
func StartHourMeterConsumer() {
	go func() {
		for {
			if err := consumeHourMeterCorrections(); err != nil {
				logHourMeterConsumer.Warn(fmt.Sprintf("consumer stopped, retrying in 5s: %s", err))
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

func consumeHourMeterCorrections() error {
	mb := connection.GetMessageBroker()
	if mb.Connection == nil {
		return errors.New("message broker not connected")
	}
	ch, err := mb.Connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(hourMeterCorrectionExchange, "fanout", true, false, false, false, nil); err != nil {
		return err
	}
	// Durable, non-exclusive, no auto-delete: every instance binds the same
	// named queue, so RabbitMQ hands each message to exactly one consumer
	// (competing consumers) instead of replaying it to every instance.
	q, err := ch.QueueDeclare(hourMeterCorrectionQueue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	if err := ch.QueueBind(q.Name, "", hourMeterCorrectionExchange, false, nil); err != nil {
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

	logHourMeterConsumer.Info("hourmeter correction consumer started")
	for {
		select {
		case d, ok := <-msgs:
			if !ok {
				return errors.New("delivery channel closed")
			}
			handleHourMeterCorrection(d)
		case err := <-closeNotify:
			return fmt.Errorf("channel closed: %v", err)
		}
	}
}

func handleHourMeterCorrection(d amqp091.Delivery) {
	var msg HourMeterCorrectionMessage
	if err := json.Unmarshal(d.Body, &msg); err != nil {
		logHourMeterConsumer.Warn(fmt.Sprintf("invalid correction payload, discarding: %s", err))
		_ = d.Nack(false, false)
		return
	}

	if err := InvalidateLastStateHourMeter(msg.VehicleID); err != nil {
		logHourMeterConsumer.Warn(fmt.Sprintf("vehicle %d failed to invalidate cached hour meter: %s", msg.VehicleID, err))
		_ = d.Nack(false, true) // requeue, redis may just be a transient blip
		return
	}

	logHourMeterConsumer.Info(fmt.Sprintf("vehicle %d cached hour meter invalidated, next packet will re-read DB", msg.VehicleID))
	_ = d.Ack(false)
}
