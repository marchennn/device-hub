package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type DeviceLogRaw struct {
	VehicleId   uint32          `json:"vehicle_id"`
	Timestamp   time.Time       `json:"timestamp"`
	Latitude    decimal.Decimal `json:"latitude"`
	Longitude   decimal.Decimal `json:"longitude"`
	Altitude    uint16          `json:"altitude"`
	Angle       uint16          `json:"angle"`
	Speed       uint16          `json:"speed"`
	Satelites   uint8           `json:"satelites"`
	DataPayload string          `json:"data_payload"`
}

type VehicleTelemetryStreamData struct {
	Id          uint32          `json:"id"`
	Timestamp   time.Time       `json:"timestamp"`
	Latitude    decimal.Decimal `json:"latitude"`
	Longitude   decimal.Decimal `json:"longitude"`
	Status      VehicleStatus   `json:"status"`
	FuelLevel   decimal.Decimal `json:"fuel_level"`
	Speed       uint8           `json:"speed"`
	Odometer    int64           `json:"odometer"`
	HourMeter   uint32          `json:"hour_meter"`
	VehicleType string          `json:"vehicle_type"`
	FuelPercent decimal.Decimal `json:"fuel_percent"`
	Angle       int16           `json:"angle"`
}

type VehicleTelemetryStorageData struct {
	VehicleId                      uint32                          `json:"vehicle_id"`
	Timestamp                      time.Time                       `json:"timestamp"`
	VehicleLogsRawPayload          VehicleLogsRawPayload           `json:"vehicle_logs_raw_payload"`
	VehicleFuelLogsRawPayload      *VehicleFuelLogsRawPayload      `json:"vehicle_fuel_logs_raw_payload"`
	VehicleTeltonikaDataRawPayload *VehicleTeltonikaDataRawPayload `json:"vehicle_teltonika_data_raw_payload"`
	// VehicleOBDLogsRawPayload is nil when the AVL record carries none of the
	// known OBD AVL IDs, so consumers can skip writing to vehicle_obd_raw
	// entirely instead of inserting an all-zero row.
	VehicleOBDLogsRawPayload *VehicleOBDLogsRawPayload `json:"vehicle_obd_logs_raw_payload"`
}

type VehicleLogsRawPayload struct {
	Latitude          decimal.Decimal `json:"latitude"`  //Decimal(9,6)
	Longitude         decimal.Decimal `json:"longitude"` //Decimal(9,6)
	Altitude          uint32          `json:"altitude"`
	Angle             int16           `json:"angle"`
	Speed             uint8           `json:"speed"`
	Odometer          int64           `json:"odometer"`
	HourMeter         uint32          `json:"hour_meter"`
	VehicleType       string          `json:"vehicle_type"`
	BatteryVoltage    uint16          `json:"battery_voltage"`
	PowerInput        uint16          `json:"power_input"`
	OperateStatus     bool            `json:"operate_status"`
	DigitalInput2     bool            `json:"digital_input_2"`
	GsmSignal         uint8           `json:"gsm_signal"`
	IgnitionOnCounter uint64          `json:"ignition_on_counter"`
}

type VehicleFuelLogsRawPayload struct {
	FuelLevel decimal.Decimal `json:"fuel_level"` //Decimal(9,2)
}

type VehicleTeltonikaDataRawPayload struct {
	DataPayload string `json:"data_payload"`
}

// VehicleOBDLogsRawPayload mirrors trackerv2_dev.vehicle_obd_raw (minus
// vehicle_id/timestamp/created_at, which live on the envelope/table level).
// Fields with no known/confirmed AVL ID are left at their zero value — see
// the TODO list in util/codec.ParseOBDData.
type VehicleOBDLogsRawPayload struct {
	DTC                                string          `json:"dtc"`
	EngineRPM                          uint16          `json:"engine_rpm"`
	EngineCoolantTemperature           int16           `json:"engine_coolant_temperature"`
	OilPressure                        decimal.Decimal `json:"oil_pressure"`
	OilTemperature                     int16           `json:"oil_temperature"`
	EngineHourTotal                    decimal.Decimal `json:"engine_hour_total"`
	EngineHourTotalCounted             decimal.Decimal `json:"engine_hour_total_counted"`
	VehicleOdometerReading             decimal.Decimal `json:"vehicle_odometer_reading"`
	FuelLevelPercent                   decimal.Decimal `json:"fuel_level_percent"`
	FuelPressure                       decimal.Decimal `json:"fuel_pressure"`
	FuelUsedToday                      decimal.Decimal `json:"fuel_used_today"`
	FuelConsumed                       decimal.Decimal `json:"fuel_consumed"`
	FuelConsumedCounted                decimal.Decimal `json:"fuel_consumed_counted"`
	AverageFuelConsumption             decimal.Decimal `json:"average_fuel_consumption"`
	CalculatedInstantFuelRate          decimal.Decimal `json:"calculated_instant_fuel_rate"`
	CalculatedInstantFuelConsumption   decimal.Decimal `json:"calculated_instant_fuel_consumption"`
	CalculatedEngineLoadValue          decimal.Decimal `json:"calculated_engine_load_value"`
	OBDModuleVoltage                   decimal.Decimal `json:"obd_module_voltage"`
	IntakeAirTemperature               int16           `json:"intake_air_temperature"`
	CommandedBoostPressureA            decimal.Decimal `json:"commanded_boost_pressure_a"`
	BoostPressureSensorA               decimal.Decimal `json:"boost_pressure_sensor_a"`
	CommandedBoostPressureB            decimal.Decimal `json:"commanded_boost_pressure_b"`
	BoostPressureSensorB               decimal.Decimal `json:"boost_pressure_sensor_b"`
	TransmissionActualGear             int8            `json:"transmission_actual_gear"`
	RelativeAcceleratorPedalPosition   decimal.Decimal `json:"relative_accelerator_pedal_position"`
	ExhaustPressureSensorBank1         decimal.Decimal `json:"exhaust_pressure_sensor_bank_1"`
	ExhaustPressureSensorBank2         decimal.Decimal `json:"exhaust_pressure_sensor_bank_2"`
	ExhaustGasTemperatureBank1Sensor1  int16           `json:"exhaust_gas_temperature_bank_1_sensor_1"`
	ExhaustGasTemperatureBank1Sensor2  int16           `json:"exhaust_gas_temperature_bank_1_sensor_2"`
	ExhaustGasTemperatureBank1Sensor3  int16           `json:"exhaust_gas_temperature_bank_1_sensor_3"`
	ExhaustGasTemperatureBank1Sensor4  int16           `json:"exhaust_gas_temperature_bank_1_sensor_4"`
	ExhaustGasTemperatureBank2Sensor1  int16           `json:"exhaust_gas_temperature_bank_2_sensor_1"`
	ExhaustGasTemperatureBank2Sensor2  int16           `json:"exhaust_gas_temperature_bank_2_sensor_2"`
	ExhaustGasTemperatureBank2Sensor3  int16           `json:"exhaust_gas_temperature_bank_2_sensor_3"`
	ExhaustGasTemperatureBank2Sensor4  int16           `json:"exhaust_gas_temperature_bank_2_sensor_4"`
	DefTankTemperature                 int16           `json:"def_tank_temperature"`
	DefTankLevel                       decimal.Decimal `json:"def_tank_level"`
	DpfGpfSoot                         decimal.Decimal `json:"dpf_gpf_soot"`
	DpfRegenerativeInProgress          bool            `json:"dpf_regenerative_in_progress"`
	NoxSensorConcentrationBank1Sensor1 decimal.Decimal `json:"nox_sensor_concentration_bank_1_sensor_1"`
	NoxSensorConcentrationBank1Sensor2 decimal.Decimal `json:"nox_sensor_concentration_bank_1_sensor_2"`
	NoxSensorConcentrationBank1Sensor3 decimal.Decimal `json:"nox_sensor_concentration_bank_1_sensor_3"`
}
