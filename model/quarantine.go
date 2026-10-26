package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type QuarantineRecord struct {
	VehicleId       uint32          `json:"vehicle_id"`
	Reason          string          `json:"reason"`
	DeviceTimestamp time.Time       `json:"device_timestamp"`
	ReceivedAt      time.Time       `json:"received_at"`
	Latitude        decimal.Decimal `json:"latitude"`
	Longitude       decimal.Decimal `json:"longitude"`
	Satelites       uint8           `json:"satelites"`
	Priority        uint8           `json:"priority"`
	DataPayload     string          `json:"data_payload"`
}
