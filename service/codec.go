package service

import (
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"encoding/binary"
	"fmt"
	"log/slog"
)

var logService *slog.Logger = logger.GetLogger("service codec")

func CodecHandler(vehicleID **uint32, payload []byte, totalByte int) ([]byte, bool) {
	dataResponse := make([]byte, 1)
	if imeiResult, err := codec.ParsingImei(payload[:totalByte]); err == nil {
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

	if dataPayload, err := codec.ParsingPayload(payload[:totalByte]); err == nil {
		logService.Info(fmt.Sprintf("vehicle %d using protocol codec %X", **vehicleID, dataPayload.CodecType))
		go DataGathering(**vehicleID, dataPayload.Payload)
		dataResponse = make([]byte, 4)
		binary.BigEndian.PutUint32(dataResponse, uint32(dataPayload.TotalPacketData))
		return dataResponse, true
	}
	return dataResponse, false
}

func CodecControl() []byte {
	return []byte{}
}
