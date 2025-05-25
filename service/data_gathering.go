package service

import (
	"device_hub_service/model"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"

	"github.com/shopspring/decimal"
)

var logDataGathering *slog.Logger = logger.GetLogger("service data_gathering")

func DataGathering(vehicleID uint32, payload []codec.CodecPayload) {
	for _, dt := range payload {
		vehicleInfo, err := repository.GetVehicleDataCalculation(vehicleID)
		if err != nil {
			logDataGathering.Warn(fmt.Sprintf("error vehicle calculation info : %s", err))
			continue
		}
		DataPackageDataRaw(vehicleID, &dt)
		DataVehicleTelemetyryStreamData(vehicleID, &dt, vehicleInfo) // TODO : move to stream data processing service
		DataVehicleStorage(vehicleID, &dt, vehicleInfo)              // TODO : move to stream data processing service)
	}
}

func DataPackageDataRaw(vehicleID uint32, data *codec.CodecPayload) {
	dataPayloadByte, err := json.Marshal(data)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error json data payload : %s", err))
	}
	dataPayload := string(dataPayloadByte)
	result := &model.DeviceLogRaw{
		VehicleId:   vehicleID,
		Timestamp:   data.Timestamp,
		Longitude:   data.Longitude,
		Latitude:    data.Latitude,
		Altitude:    data.Altitude,
		Angle:       data.Angle,
		Speed:       data.Speed,
		Satelites:   data.Satelites,
		DataPayload: dataPayload,
	}
	go BroadcastPayload("vehicle1.telemetry", "raw", result)
}

func DataVehicleTelemetyryStreamData(vehicleID uint32, data *codec.CodecPayload, vehicleInfo *model.VehicleInfo) {
	result := new(model.VehicleTelemetyryStreamData)
	result.Id = vehicleID
	result.Timestamp = data.Timestamp
	result.Latitude = data.Latitude
	result.Longitude = data.Longitude

	var operateStatus bool
	if val, ok := data.Avl_record["1"].(uint8); ok {
		if val == 1 {
			operateStatus = true
		} else {
			operateStatus = false
		}
	}
	var status model.VehicleStatus = "STOPPED"
	var speedData uint16 = 10
	if vehicleInfo.SpeedMinimumThreshold != nil {
		speedData = *vehicleInfo.SpeedMinimumThreshold
	}
	if operateStatus && data.Speed > speedData {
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
		result.FuelLevel = decimal.NewFromFloat(fuelLevel).Round(6)
	}
	result.Speed = uint8(data.Speed)
	result.Odometer = 10 //ToDo : Need Calculation
	result.FuelPercent = decimal.NewFromFloat(100).Mul(result.FuelLevel).Div(decimal.NewFromFloat(vehicleInfo.FuelTank)).Round(6)
	result.Angle = int16(data.Angle)
	result.OperatingTime = 10 //ToDo : Need Calculation
	go BroadcastPayload("vehicle1.telemetry", "stream", result)
}

func DataVehicleStorage(vehicleID uint32, data *codec.CodecPayload, vehicleInfo *model.VehicleInfo) {
	vehicleTelemetryStorageData := new(model.VehicleTelemetryStorageData)
	vehicleTelemetryStorageData.VehicleId = vehicleID
	vehicleTelemetryStorageData.Timestamp = data.Timestamp

	vehicleTelemetryStorageData.VehicleLogsRawPayload.Latitude = data.Latitude
	vehicleTelemetryStorageData.VehicleLogsRawPayload.Longitude = data.Longitude
	vehicleTelemetryStorageData.VehicleLogsRawPayload.Altitude = uint32(data.Altitude)
	vehicleTelemetryStorageData.VehicleLogsRawPayload.Angle = int16(data.Angle)
	vehicleTelemetryStorageData.VehicleLogsRawPayload.Speed = uint8(data.Speed)
	if val, ok := data.Avl_record["67"].(uint16); ok {
		vehicleTelemetryStorageData.VehicleLogsRawPayload.BatteryVoltage = val
	}
	if val, ok := data.Avl_record["66"].(uint16); ok {
		vehicleTelemetryStorageData.VehicleLogsRawPayload.PowerInput = val
	}
	if val, ok := data.Avl_record["1"].(uint8); ok {
		if val == 1 {
			vehicleTelemetryStorageData.VehicleLogsRawPayload.OperateStatus = true
		} else {
			vehicleTelemetryStorageData.VehicleLogsRawPayload.OperateStatus = false
		}
	}
	if val, ok := data.Avl_record["2"].(uint8); ok {
		if val == 1 {
			vehicleTelemetryStorageData.VehicleLogsRawPayload.DigitalInput2 = true
		} else {
			vehicleTelemetryStorageData.VehicleLogsRawPayload.DigitalInput2 = false
		}
	}
	if val, ok := data.Avl_record["21"].(uint8); ok {
		vehicleTelemetryStorageData.VehicleLogsRawPayload.GsmSignal = val * 20
	}
	if val, ok := data.Avl_record["449"].(uint64); ok {
		vehicleTelemetryStorageData.VehicleLogsRawPayload.IgnitionOnCounter = val
	}

	vehicleFuelLogsRaw := new(model.VehicleFuelLogsRawPayload)
	if val, ok := data.Avl_record["9"].(uint16); ok {
		var fuelLevel float64 = 0.0
		for iter, coef := range vehicleInfo.FuelCalibrationCoefficients {
			fuelLevel += coef * math.Pow(float64(val), float64(iter))
		}
		if fuelLevel < 0 {
			fuelLevel = 0
		}
		vehicleFuelLogsRaw.FuelLevel = decimal.NewFromFloat(fuelLevel).Round(6)
	}
	vehicleTelemetryStorageData.VehicleFuelLogsRawPayload = vehicleFuelLogsRaw

	vehicleTeltonikaDataRaw := new(model.VehicleTeltonikaDataRawPayload)
	dataPayloadByte, err := json.Marshal(data)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error json data payload : %s", err))
	}
	dataPayload := string(dataPayloadByte)
	vehicleTeltonikaDataRaw.DataPayload = dataPayload
	vehicleTelemetryStorageData.VehicleTeltonikaDataRawPayload = vehicleTeltonikaDataRaw
	go BroadcastPayload("vehicle1.telemetry", "storage", vehicleTelemetryStorageData)
}
