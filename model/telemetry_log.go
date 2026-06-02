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

type VehicleTelemetyryStreamData struct {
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
