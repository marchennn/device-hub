package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type DeviceLogRaw struct {
	VehicleId   uint32                 `json:"vehicle_id"`
	Timestamp   time.Time              `json:"timestamp"`
	Latitude    decimal.Decimal        `json:"latitude"`
	Longitude   decimal.Decimal        `json:"longitude"`
	Altitude    uint16                 `json:"altitude"`
	Angle       uint16                 `json:"angle"`
	Speed       uint16                 `json:"speed"`
	Satelites   uint8                  `json:"satelites"`
	DataPayload map[string]interface{} `json:"data_payload"`
}
