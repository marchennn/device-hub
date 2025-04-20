package service

import (
	"device_hub_service/connection"
	"device_hub_service/model"
	"device_hub_service/util/logger"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/rabbitmq/amqp091-go"
)

var (
	logBroadCast *slog.Logger = logger.GetLogger("service broadcast")
)

func BroadcastPayloadCodec(payload *model.DeviceLog) {
	conn := connection.GetMessageBroker()
	ch, err := conn.Connection.Channel()
	if err != nil {
		logBroadCast.Warn(fmt.Sprintf("error channel : %s", err))
		return
	}
	defer ch.Close()
	exchangeName := "payload_device"
	err = ch.ExchangeDeclare(exchangeName,
		"direct",
		false,
		true,
		false,
		false,
		nil)
	if err != nil {
		logBroadCast.Warn(fmt.Sprintf("error exchange : %s", err))
		return
	}
	byte_send, err := json.Marshal(payload)
	if err != nil {
		logBroadCast.Warn(fmt.Sprintf("error json : %s", err))
		return
	}
	err = ch.Publish(exchangeName,
		"",
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        byte_send,
		},
	)
	if err != nil {
		logBroadCast.Warn(fmt.Sprintf("error publish : %s", err))
		return
	}
	logShow := string(byte_send)
	logBroadCast.Info(fmt.Sprintf("broadcast data payload from vehicle %d : %s", payload.VehicleId, logShow))
}
