package model

type VehicleStatus string
type VehicleInfo struct {
	VehicleType                 string
	SpeedMinimumThreshold       *uint16
	FuelTank                    float64
	FuelCalibrationCoefficients []float64
}
