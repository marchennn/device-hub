package service

import (
	"device_hub_service/model"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"math"

	"github.com/shopspring/decimal"
)

var logDataGathering *slog.Logger = logger.GetLogger("service data_gathering")

func DataGathering(vehicleID uint32, payload []codec.CodecPayload) {
	for _, dt := range payload {
		DataPackageDataRaw(vehicleID, &dt)
		DataVehicleTelemetyryStreamData(vehicleID, &dt) // TODO : move to stream data processing service
		// DataVehicleStorage(vehicleID, &dt) // TODO : move to stream data processing service
	}
}

func DataPackageDataRaw(vehicleID uint32, data *codec.CodecPayload) {
	result := &model.DeviceLogRaw{
		VehicleId:   vehicleID,
		Timestamp:   data.Timestamp,
		Longitude:   data.Longitude,
		Latitude:    data.Latitude,
		Altitude:    data.Altitude,
		Angle:       data.Angle,
		Speed:       data.Speed,
		Satelites:   data.Satelites,
		DataPayload: data.Avl_record,
	}
	go BroadcastPayload("vehicle.telemetry", "raw", result)
}

func DataVehicleTelemetyryStreamData(vehicleID uint32, data *codec.CodecPayload) {
	vehicleInfo, err := repository.GetVehicleDataCalculation(vehicleID)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error vehicle calculation info : %s", err))
		return
	}
	fmt.Println(vehicleInfo)
	result := new(model.VehicleTelemetyryStreamData)
	result.Id = vehicleID
	result.Timestamp = data.Timestamp
	result.Latitude = decimal.NewFromFloat(data.Latitude)
	result.Longitude = decimal.NewFromFloat(data.Longitude)

	var operateStatus bool
	if val, ok := data.Avl_record["1"].(uint8); ok {
		if val == 1 {
			operateStatus = true
		} else {
			operateStatus = false
		}
	}
	var status model.VehicleStatus = "STOPPED"
	if operateStatus && data.Speed > vehicleInfo.SpeedMinimumThreshold {
		status = "OPERATING"
	} else if operateStatus && vehicleInfo.VehicleType != "EXCAVATOR" {
		status = "OPERATING"
	} else if operateStatus {
		status = "IDLE"
	}
	result.Status = status
	if val, ok := data.Avl_record["9"].(uint16); ok {
		var fuelLevel float64 = 0.0
		for iter, coef := range vehicleInfo.FuelCalibrationCoefficients {
			fuelLevel += coef * math.Pow(float64(val), float64(iter))
		}
		if fuelLevel < 0 {
			fuelLevel = 0
		}
		result.FuelLevel = decimal.NewFromFloat(fuelLevel)
	}
	result.Speed = uint8(data.Speed)
	result.Odometer = 10
	result.FuelPercent = decimal.NewFromFloat(100).Mul(result.FuelLevel).Div(decimal.NewFromFloat(vehicleInfo.FuelTank))
	result.Angle = int16(data.Angle)
	result.OperatingTime = 10
	go BroadcastPayload("vehicle.telemetry", "stream", result)
}

// func DataVehicleStorage(vehicleID uint32, data *codec.CodecPayload) {
// 	// vehicleInfo, err := repository.GetVehicleDataCalculation(imei)
// 	// if err != nil {
// 	// 	logDataGathering.Warn(fmt.Sprintf("error vehicle calculation info : %s", err))
// 	// 	return
// 	// }
// 	// for _, dt := range payload {
// 	// 	dataBroadcast := new(model.DeviceLog)
// 	// 	dataBroadcast.Timestamp = dt.Timestamp
// 	// 	dataBroadcast.VehicleId = vehicleInfo.VehicleId
// 	// 	dataBroadcast.Latitude = dt.Latitude
// 	// 	dataBroadcast.Longitude = dt.Longitude
// 	// 	dataBroadcast.Altitude = dt.Altitude
// 	// 	dataBroadcast.Angle = dt.Angle
// 	// 	dataBroadcast.Speed = dt.Speed
// 	// 	if val, ok := dt.Avl_record["67"].(uint16); ok {
// 	// 		dataBroadcast.BatteryVoltage = val
// 	// 	}
// 	// 	if val, ok := dt.Avl_record["9"].(uint16); ok {
// 	// 		var result float64 = 0.0
// 	// 		for iter, coef := range vehicleInfo.FuelCalibrationCoefficients {
// 	// 			result += coef * math.Pow(float64(val), float64(iter))
// 	// 		}
// 	// 		dataBroadcast.FuelLevel = result
// 	// 	}
// 	// 	if val, ok := dt.Avl_record["66"].(uint16); ok {
// 	// 		dataBroadcast.PowerInput = val
// 	// 	}
// 	// 	if val, ok := dt.Avl_record["1"].(uint8); ok {
// 	// 		if val == 1 {
// 	// 			dataBroadcast.OperateStatus = true
// 	// 		} else {
// 	// 			dataBroadcast.OperateStatus = false
// 	// 		}
// 	// 	}
// 	// 	if val, ok := dt.Avl_record["2"].(uint8); ok {
// 	// 		if val == 1 {
// 	// 			dataBroadcast.DigitalInput2 = true
// 	// 		} else {
// 	// 			dataBroadcast.DigitalInput2 = false
// 	// 		}
// 	// 	}
// 	// 	if val, ok := dt.Avl_record["21"].(uint8); ok {
// 	// 		dataBroadcast.GsmSignal = val * 20
// 	// 	}
// 	// 	if val, ok := dt.Avl_record["449"].(uint64); ok {
// 	// 		dataBroadcast.IgnitionOnCounter = val
// 	// 	}
// 	// 	dataBroadcast.DataPayload = dt.Avl_record
// 	// 	go BroadcastPayload("vehicle.telemetry", "storage", result)
// 	// }
// }
