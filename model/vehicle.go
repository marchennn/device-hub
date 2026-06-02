package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type VehicleStatus string
type VehicleInfo struct {
	VehicleType                 string
	SpeedMinimumThreshold       *uint16
	HourMeter                   uint32
	FuelTank                    float64
	FuelCalibrationCoefficients []float64
}

type LastState struct {
	Latitude  decimal.Decimal `json:"latitude"`
	Longitude decimal.Decimal `json:"longitude"`
	Timestamp time.Time       `json:"timestamp"`
	Odometer  int64           `json:"odometer"`
}

// ToDo: Optimize this struct if needed later
type VehicleLastStateHour struct {
	Latitude      decimal.Decimal `json:"latitude"`
	Longitude     decimal.Decimal `json:"longitude"`
	Timestamp     time.Time       `json:"timestamp"`
	HourMeter     uint32          `json:"hour_meter"`
	OperateStatus bool            `json:"operate_status"`
}
