package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// FeatureIDOBD is the vehicle_features.feature_id marking a vehicle as
// having an OBD dongle attached, gating the OBD (II)-only AVL elements in
// util/codec.ParseOBDData (CAN adapters elements don't need it).
const FeatureIDOBD = 3

type VehicleStatus string
type VehicleInfo struct {
	VehicleType                 string
	SpeedMinimumThreshold       *uint16
	HourMeter                   uint32
	FuelTank                    float64
	FuelCalibrationCoefficients []float64
	HasOBD                      bool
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
