package service

import (
	"device_hub_service/repository"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
)

var logDevice *slog.Logger = logger.GetLogger("service device")

func CheckVehicleExist(imei string) bool {
	res, err := repository.CheckDeviceExist(imei)
	if err != nil {
		logDevice.Warn(fmt.Sprintf("database query error : %s", err))
	}
	if !res {
		logDevice.Info(fmt.Sprintf("device %s is not found", imei))
	}
	return res
}
