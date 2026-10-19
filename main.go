package main

import (
	"device_hub_service/config"
	"device_hub_service/connection"
	"device_hub_service/database"
	"device_hub_service/redist"
	server_tcp "device_hub_service/server"
	"device_hub_service/service"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
)

func main() {
	var log *slog.Logger
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("error panic -> %s", r)
			if log != nil {
				log.Error(msg)
			} else {
				fmt.Println(msg)
			}
		}
	}()
	cf := config.GetConfig()
	logger.SetDefaultLogger(cf.LEVEL_LOGGER)
	log = logger.GetLogger("main")
	log.Info(">>>>>Start Server<<<<<")
	defer func() {
		log.Error(">>>>>stop service<<<<<")
	}()
	redist.SetMessangerRD(cf.REDIST_HOST, cf.REDIST_PORT)
	redis := redist.GetRedis()
	redis.Connect()
	defer redis.Close()
	database.SetDBCredsURL(cf.DATABASE_URL)
	db := database.GetDBCreds()
	db.Connect()
	defer db.Close()
	connection.SetMessangerBrokerURL(cf.RABBITMQ_URL)
	mg := connection.GetMessageBroker()
	mg.Connect()
	defer mg.Close()
	// TODO: switch back to service.StartStarterConsumer() (RabbitMQ live
	// trigger) once the BE side publishing starter-control events is ready.
	service.StartStarterPoller()
	service.StartGeofenceConsumer()
	service.StartHourMeterConsumer()
	tcp := server_tcp.GetTcpServer(cf.SERVER_HOST, cf.SERVER_PORT)
	tcp.Start()
	msg := <-tcp.Done
	panic(fmt.Sprintf("Server tcp close : %s", msg))
}
