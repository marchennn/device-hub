package service

import (
	"device_hub_service/model"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"math"
)

var logDataGathering *slog.Logger = logger.GetLogger("service data_gathering")

func DataGathering(imei string, payload []codec.CodecPayload) {
	logDataGathering.Info("data processed")
	vehicleInfo, err := repository.GetVehicleDataCalculation(imei)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error vehicle calculation info : %s", err))
		return
	}
	for _, dt := range payload {
		dataBroadcast := model.DeviceLog{}
		dataBroadcast.Timestamp = dt.Timestamp
		dataBroadcast.VehicleId = vehicleInfo.VehicleId
		dataBroadcast.Latitude = dt.Latitude
		dataBroadcast.Longitude = dt.Longitude
		dataBroadcast.Altitude = dt.Altitude
		dataBroadcast.Angle = dt.Angle
		dataBroadcast.Speed = dt.Speed
		if val, ok := dt.Avl_record["67"].(uint16); ok {
			dataBroadcast.BatteryVoltage = val
		}
		if val, ok := dt.Avl_record[""].(uint16); ok {
			var result float64 = 0.0
			for iter, coef := range vehicleInfo.FuelCalibrationCoefficients {
				result += coef * math.Pow(float64(val), float64(iter))
			}
			dataBroadcast.FuelLevel = result
		}
		if val, ok := dt.Avl_record["66"].(uint16); ok {
			dataBroadcast.PowerInput = val
		}
		if val, ok := dt.Avl_record["1"].(uint8); ok {
			if val == 1 {
				dataBroadcast.OperateStatus = true
			} else {
				dataBroadcast.OperateStatus = false
			}
		}
		if val, ok := dt.Avl_record["2"].(uint8); ok {
			if val == 1 {
				dataBroadcast.DigitalInput2 = true
			} else {
				dataBroadcast.DigitalInput2 = false
			}
		}
		if val, ok := dt.Avl_record["21"].(uint8); ok {
			dataBroadcast.GsmSignal = val * 20
		}
		if val, ok := dt.Avl_record["449"].(uint64); ok {
			dataBroadcast.IgnitionOnCounter = val
		}
		dataBroadcast.DataPayload = dt.Avl_record
		go BroadcastPayloadCodec(&dataBroadcast)
	}
}
