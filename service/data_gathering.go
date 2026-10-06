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
	"sync"

	"github.com/shopspring/decimal"
)

var logDataGathering *slog.Logger = logger.GetLogger("service data_gathering")

// vehicleLocks serializes DataGathering per vehicleID. Each packet is
// dispatched via its own goroutine (see codec.go), so without this,
// back-to-back packets for the same vehicle can run concurrently and race
// on the Redis-cached hour meter state (read-modify-write), silently
// dropping increments.
var vehicleLocks sync.Map // map[uint32]*sync.Mutex

func lockVehicle(vehicleID uint32) func() {
	v, _ := vehicleLocks.LoadOrStore(vehicleID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// hour-meter accounting and OPERATING status must not depend on GPS speed.
func usesHourMeter(vehicleType string) bool {
	switch vehicleType {
	case "EXCAVATOR", "WHEEL_LOADER", "BULLDOZER", "GRADER", "WHEEL_TRACKTOR":
		return true
	default:
		return false
	}
}

func DataGathering(vehicleID uint32, payload []codec.CodecPayload) {
	unlock := lockVehicle(vehicleID)
	defer unlock()

	vehicleInfo, err := repository.GetVehicleDataCalculation(vehicleID)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error vehicle calculation info: %s", err))
		return
	}

	seenPositions := make(map[string]bool)

	for i := range payload {
		dt := &payload[i]

		if dt.Latitude.Equal(decimal.Zero) && dt.Longitude.Equal(decimal.Zero) {
			logDataGathering.Debug("skip zero coordinates")
			continue
		}

		key := fmt.Sprintf("%s:%s:%v", dt.Latitude.String(), dt.Longitude.String(), dt.Timestamp)
		if _, exists := seenPositions[key]; exists {
			logDataGathering.Debug(fmt.Sprintf(
				"skip duplicate coord: lat=%s, lon=%s, ts=%v",
				dt.Latitude, dt.Longitude, dt.Timestamp,
			))
			continue
		}
		seenPositions[key] = true

		if usesHourMeter(vehicleInfo.VehicleType) {
			hourMeter, overridden := uint32(0), false
			if vehicleInfo.HasOBD {
				hourMeter, overridden = codec.EngineHourTotalCountedSeconds(dt.Avl_record)
			}
			if overridden {
				dt.HourMeter = hourMeter
			} else {
				processExcavatorHourMeter(vehicleID, dt)
			}
			dt.Odometer = 0
		} else {
			processVehicleOdometer(dt)
			dt.HourMeter = 0
		}

		DataPackageDataRaw(vehicleID, dt)
		DataVehicleTelemetryStreamData(vehicleID, dt, vehicleInfo)
		DataVehicleStorage(vehicleID, dt, vehicleInfo)
	}
}

func calcFuelLevel(avlRecord map[string]any, coefficients []float64) decimal.Decimal {
	val, ok := avlRecord["9"].(uint16)
	if !ok || len(coefficients) == 0 {
		return decimal.Zero
	}
	var level float64
	for i, coef := range coefficients {
		level += coef * math.Pow(float64(val), float64(i))
	}
	if level < 0 {
		level = 0
	}
	return decimal.NewFromFloat(level).Round(6)
}

// resolveFuelLevel returns fuel level in liters and fuel percent, preferring
// the CAN adapters Fuel Level (AVL 89) over the calibrated analog-sensor
// estimate whenever the vehicle has an OBD/CAN device attached (hasOBD) and
// the packet carries it, since it comes straight from the vehicle instead of
// a derived approximation.
func resolveFuelLevel(avlRecord map[string]any, hasOBD bool, fuelTank float64, coefficients []float64) (decimal.Decimal, decimal.Decimal) {
	tank := decimal.NewFromFloat(fuelTank)

	if hasOBD {
		if percent, ok := codec.CANFuelLevelPercent(avlRecord); ok {
			fuelPercent := decimal.NewFromInt(int64(percent))
			if tank.IsZero() {
				return decimal.Zero, fuelPercent
			}
			return fuelPercent.Mul(tank).Div(decimal.NewFromInt(100)).Round(6), fuelPercent
		}
	}

	fuelLevel := calcFuelLevel(avlRecord, coefficients)
	if tank.IsZero() {
		return fuelLevel, decimal.Zero
	}
	return fuelLevel, decimal.NewFromInt(100).Mul(fuelLevel).Div(tank).Round(6)
}

func DataPackageDataRaw(vehicleID uint32, data *codec.CodecPayload) {
	dataPayloadByte, err := json.Marshal(data)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error json data payload : %s", err))
		return
	}
	result := &model.DeviceLogRaw{
		VehicleId:   vehicleID,
		Timestamp:   data.Timestamp,
		Longitude:   data.Longitude,
		Latitude:    data.Latitude,
		Altitude:    data.Altitude,
		Angle:       data.Angle,
		Speed:       data.Speed,
		Satelites:   data.Satelites,
		DataPayload: string(dataPayloadByte),
	}
	go BroadcastPayload("vehicle.telemetry", "raw", result)
}

func determineVehicleStatus(
	vehicleType string,
	ignition bool,
	digitalInput1 bool,
	speed uint16,
	speedThreshold uint16,
) model.VehicleStatus {
	if !ignition {
		return "STOPPED"
	}

	if vehicleType == "EXCAVATOR" {
		if digitalInput1 {
			return "OPERATING"
		}

		return "IDLE"
	}

	if speed > speedThreshold || usesHourMeter(vehicleType) {
		return "OPERATING"
	}

	return "IDLE"
}

func DataVehicleTelemetryStreamData(vehicleID uint32, data *codec.CodecPayload, vehicleInfo *model.VehicleInfo) {
	result := new(model.VehicleTelemetryStreamData)
	result.Id = vehicleID
	result.VehicleType = vehicleInfo.VehicleType
	result.Timestamp = data.Timestamp
	result.Latitude = data.Latitude
	result.Longitude = data.Longitude

	var ignition bool
	if val, ok := data.Avl_record["239"].(uint8); ok {
		ignition = val == 1
	}

	var digitalInput1 bool
	if val, ok := data.Avl_record["1"].(uint8); ok {
		digitalInput1 = val == 1
	}

	speedThreshold := uint16(5)
	if vehicleInfo.SpeedMinimumThreshold != nil {
		speedThreshold = *vehicleInfo.SpeedMinimumThreshold
	}

	result.Status = determineVehicleStatus(
		vehicleInfo.VehicleType,
		ignition,
		digitalInput1,
		data.Speed,
		speedThreshold,
	)

	result.FuelLevel, result.FuelPercent = resolveFuelLevel(data.Avl_record, vehicleInfo.HasOBD, vehicleInfo.FuelTank, vehicleInfo.FuelCalibrationCoefficients)

	result.Odometer = data.Odometer
	result.HourMeter = data.HourMeter
	result.Speed = uint8(data.Speed)
	result.Angle = int16(data.Angle)

	go BroadcastPayload("vehicle.telemetry", "stream", result)
}

func DataVehicleStorage(vehicleID uint32, data *codec.CodecPayload, vehicleInfo *model.VehicleInfo) {

	storage := new(model.VehicleTelemetryStorageData)
	storage.VehicleId = vehicleID
	storage.Timestamp = data.Timestamp

	raw := &storage.VehicleLogsRawPayload
	raw.Latitude = data.Latitude
	raw.Longitude = data.Longitude
	raw.Altitude = uint32(data.Altitude)
	raw.Angle = int16(data.Angle)
	raw.Speed = uint8(data.Speed)
	raw.Odometer = data.Odometer
	raw.HourMeter = data.HourMeter
	raw.VehicleType = vehicleInfo.VehicleType

	if val, ok := data.Avl_record["67"].(uint16); ok {
		raw.BatteryVoltage = val
	}
	if val, ok := data.Avl_record["66"].(uint16); ok {
		raw.PowerInput = val
	}
	if val, ok := data.Avl_record["239"].(uint8); ok {
		raw.OperateStatus = val == 1
	}
	if val, ok := data.Avl_record["1"].(uint8); ok {
		raw.DigitalInput2 = val == 1
	}
	if val, ok := data.Avl_record["21"].(uint8); ok {
		raw.GsmSignal = val * 20
	}
	if val, ok := data.Avl_record["449"].(uint64); ok {
		raw.IgnitionOnCounter = val
	}

	fuelLevel, _ := resolveFuelLevel(data.Avl_record, vehicleInfo.HasOBD, vehicleInfo.FuelTank, vehicleInfo.FuelCalibrationCoefficients)
	storage.VehicleFuelLogsRawPayload = &model.VehicleFuelLogsRawPayload{
		FuelLevel: fuelLevel,
	}

	// nil when the packet carries none of the known OBD AVL IDs.
	storage.VehicleOBDLogsRawPayload = codec.ParseOBDData(data.Avl_record, vehicleInfo.HasOBD)

	dataPayloadByte, err := json.Marshal(data)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("error json data payload : %s", err))
		return
	}
	storage.VehicleTeltonikaDataRawPayload = &model.VehicleTeltonikaDataRawPayload{
		DataPayload: string(dataPayloadByte),
	}

	go BroadcastPayload("vehicle.telemetry", "storage", storage)
}
