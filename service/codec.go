package service

import (
	"device_hub_service/filter"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"encoding/binary"
	"fmt"
	"log/slog"
	"time"
)

var logService *slog.Logger = logger.GetLogger("service codec")

func CodecHandler(vehicleID **uint32, packet []byte) ([]byte, bool) {
	dataResponse := make([]byte, 1)
	if imeiResult, err := codec.ParsingImei(packet); err == nil {
		logService.Info(fmt.Sprintf("device %s connected", imeiResult))
		vehiclIDFetch, err := repository.GetVehicleIDByIMEI(imeiResult)
		if err != nil {
			logService.Info(fmt.Sprintf("device %s not registered", imeiResult))
			return dataResponse, false
		}
		logService.Info(fmt.Sprintf("device %s is identified as vehicle %d", imeiResult, vehiclIDFetch))
		*vehicleID = new(uint32)
		**vehicleID = vehiclIDFetch
		dataResponse = []byte{1}
		return dataResponse, true
	}

	if *vehicleID == nil {
		return dataResponse, false
	}

	if dataPayload, err := codec.ParsingPayload(packet); err == nil {
		logService.Info(fmt.Sprintf("vehicle %d using protocol codec %X", **vehicleID, dataPayload.CodecType))
		validPayload, rejected := filter.FilterValidTimestamps(**vehicleID, dataPayload.Payload, time.Now().UTC())
		if len(rejected) > 0 {
			go PublishQuarantine(**vehicleID, rejected, time.Now().UTC())
		}
		if len(validPayload) > 0 {
			go DataGathering(**vehicleID, validPayload)
			go PublishGeofenceEvents(**vehicleID, validPayload)
		}
		dataResponse = make([]byte, 4)
		binary.BigEndian.PutUint32(dataResponse, uint32(dataPayload.TotalPacketData))
		return dataResponse, true
	}
	return dataResponse, false
}
