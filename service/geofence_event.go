package service

import (
	"context"
	"device_hub_service/connection"
	"device_hub_service/model"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/shopspring/decimal"
)

// geofenceEventExchange is declared by BE too, so the arguments must match
// exactly (topic, durable, no auto-delete). Routing key is "enter" / "exit".
const geofenceEventExchange = "vehicle.geofence"

var logGeofenceEvent *slog.Logger = logger.GetLogger("service geofence event")

// PublishGeofenceEvents publishes an ENTER/EXIT event for every record in
// payload that was triggered by a geozone crossing. Publishing is
// best-effort: a failure is logged and never blocks data processing.
func PublishGeofenceEvents(vehicleID uint32, payload []codec.CodecPayload) {
	for i := range payload {
		dt := &payload[i]
		slot, eventType, ok := codec.ParseGeofenceEvent(dt)
		if !ok {
			continue
		}
		if dt.Latitude.Equal(decimal.Zero) && dt.Longitude.Equal(decimal.Zero) {
			logGeofenceEvent.Debug("skip geofence event with zero coordinates")
			continue
		}

		geofenceID, err := repository.GetGeofenceIDBySlot(vehicleID, slot)
		if err != nil {
			logGeofenceEvent.Warn(fmt.Sprintf("vehicle %d slot %d lookup error : %s", vehicleID, slot, err))
			continue
		}
		if geofenceID == nil {
			logGeofenceEvent.Warn(fmt.Sprintf("vehicle %d slot %d not found in geofences, publishing with null geofence_id", vehicleID, slot))
		}

		event := model.GeofenceEvent{
			VehicleID:  vehicleID,
			GeofenceID: geofenceID,
			Slot:       slot,
			Event:      eventType,
			Timestamp:  dt.Timestamp.UTC().Format(time.RFC3339),
			Latitude:   dt.Latitude.StringFixed(6),
			Longitude:  dt.Longitude.StringFixed(6),
		}
		if err := publishGeofenceEvent(&event); err != nil {
			logGeofenceEvent.Warn(fmt.Sprintf("vehicle %d slot %d publish error : %s", vehicleID, slot, err))
		}
	}
}

func publishGeofenceEvent(event *model.GeofenceEvent) error {
	mb := connection.GetMessageBroker()
	if mb.Connection == nil {
		return errors.New("message broker not connected")
	}
	ch, err := mb.Connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(geofenceEventExchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	routingKey := "enter"
	if event.Event == model.GeofenceEventExit {
		routingKey = "exit"
	}
	if err := ch.PublishWithContext(ctx, geofenceEventExchange, routingKey, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		Body:         body,
	}); err != nil {
		return err
	}
	logGeofenceEvent.Info(fmt.Sprintf("published geofence event to \"%s-%s\" with data : %s", geofenceEventExchange, routingKey, string(body)))
	return nil
}
