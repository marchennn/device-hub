package model

type VehicleDataCalculationInfo struct {
	VehicleId                   uint64
	VehicleType                 string
	SpeedThresshold             uint16
	FuelCapacity                float64
	FuelCalibrationCoefficients []float64
}
