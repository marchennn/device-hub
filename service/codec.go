package service

import (
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"encoding/binary"
	"fmt"
	"log/slog"
)

var logService *slog.Logger = logger.GetLogger("service codec")

func CodecHandler(imei *string, payload []byte, totalByte int) ([]byte, bool) {
	var dataResponse []byte

	if imeiResult, err := codec.ParsingImei(payload[:totalByte]); err == nil {
		*imei = imeiResult
		logService.Info(fmt.Sprintf("device %s connected", *imei))
		if !CheckVehicleExist(*imei) {
			return dataResponse, false
		}
		dataResponse = []byte{1}
		return dataResponse, true
	}

	if *imei == "" {
		return dataResponse, false
	}

	if dataPayload, err := codec.ParsingPayload(payload[:totalByte]); err == nil {
		logService.Info(fmt.Sprintf("device %s using protocol codec %X", *imei, dataPayload.CodecType))
		go DataGathering(*imei, dataPayload.Payload)
		dataResponse = make([]byte, 4)
		binary.BigEndian.PutUint32(dataResponse, uint32(dataPayload.TotalPacketData))
		return dataResponse, true
	}
	return dataResponse, false
}

func CodecControl() []byte {
	return []byte{}
}
