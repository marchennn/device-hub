package model

import "time"

type DeviceLog struct {
	Timestamp         time.Time              `json:"timestamp"`
	VehicleId         uint64                 `json:"vehicle_id"`
	Latitude          float64                `json:"latitude"`
	Longitude         float64                `json:"longitude"`
	Altitude          uint16                 `json:"altitude"`
	Angle             uint16                 `json:"angle"`
	Speed             uint16                 `json:"speed"`
	BatteryVoltage    uint16                 `json:"battery_voltage"`
	FuelLevel         float64                `json:"fuel_level"`
	PowerInput        uint16                 `json:"power_input"`
	OperateStatus     bool                   `json:"operate_status"`
	DigitalInput2     bool                   `json:"digital_input_2"`
	GsmSignal         uint8                  `json:"gsm_signal"`
	IgnitionOnCounter uint64                 `json:"ignition_on_counter"`
	DataPayload       map[string]interface{} `json:"data_payload"`
}
