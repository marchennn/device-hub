package service

import (
	"context"
	"device_hub_service/connection"
	"device_hub_service/filter"
	"device_hub_service/model"
	"device_hub_service/util/logger"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

const (
	quarantineExchange = "vehicle.quarantine"
	quarantinequeue    = "vehicle.quarantine.records"
)

var quarantineQueueArgs = amqp091.Table{
	"x-message-ttl": int32(7 * 24 * 60 * 60 * 1000),
	"x-max-length":  int32(100000),
	"x-overflow":    "drop-head",
}

var logQuarantine *slog.Logger = logger.GetLogger("service quarantine")

func PublishRecord(vehicleID uint32, rejected []filter.Rejected, receivedAt time.Time) {
	if err := PublishQuarantine(vehicleID, rejected, receivedAt); err != nil {
		logQuarantine.Warn(fmt.Sprintf("vehicle %d publish quarantine error: %s", vehicleID, err))
	}
}

func PublishQuarantine(vehicleID uint32, rejected []filter.Rejected, receivedAt time.Time) error {
	mb := connection.GetMessageBroker()
	if mb.Connection == nil {
		return errors.New("message broker not connected")
	}
	ch, err := mb.Connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(quarantineExchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	q, err := ch.QueueDeclare(quarantineExchange, true, false, false, false, quarantineQueueArgs)
	if err != nil {
		return err
	}
	if err := ch.QueueBind(q.Name, "#", quarantineExchange, false, nil); err != nil {
		return err
	}

	sent := 0
	for _, r := range rejected {
		payloadByte, err := json.Marshal(r.Payload)
		if err != nil {
			logQuarantine.Warn(fmt.Sprintf("vehicle %d publish quarantine error: %s", vehicleID, err))
			continue
		}
		record := model.QuarantineRecord{
			VehicleId:       vehicleID,
			Reason:          string(r.Reason),
			DeviceTimestamp: r.Payload.Timestamp,
			ReceivedAt:      receivedAt,
			Latitude:        r.Payload.Latitude,
			Longitude:       r.Payload.Longitude,
			Satelites:       r.Payload.Satelites,
			Priority:        r.Payload.Priority,
			DataPayload:     string(payloadByte),
		}
		body, err := json.Marshal(record)
		if err != nil {
			logQuarantine.Warn(fmt.Sprintf("vehicle %d error json quarantine record: %s", vehicleID, err))
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = ch.PublishWithContext(ctx, quarantineExchange, string(r.Reason), false, false, amqp091.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp091.Persistent,
			Body:         body,
		})
		cancel()
		if err != nil {
			return err
		}
		sent++
	}
	logQuarantine.Info(fmt.Sprintf("vehicle %d published %d/%d records to \"%s\"", vehicleID, sent, len(rejected), quarantineExchange))
	return nil
}
