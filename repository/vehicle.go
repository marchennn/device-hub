package repository

import (
	"context"
	"device_hub_service/database"
	"device_hub_service/model"
)

func GetVehicleDataCalculation(vehicleID uint32) (*model.VehicleInfo, error) {
	db := database.GetDBCreds()
	data := model.VehicleInfo{}
	err := db.Pool.QueryRow(context.Background(), `
		SELECT vm.vehicle_type,vg.speed_minimum_threshold, vm.fuel_tank,vf.fuel_calibration_coefficients
		FROM vehicles AS veh
		INNER JOIN vehicle_models AS vm ON vm.id=veh.vehicle_model_id
		INNER JOIN vehicle_fuel_coefficients AS vf ON vf.vehicle_id=veh.id
		INNER JOIN vehicle_gis_coefficients AS vg ON vg.vehicle_id=veh.id
		WHERE veh.id=$1
		LIMIT 1
	`, vehicleID).Scan(&data.VehicleType,
		&data.SpeedMinimumThreshold,
		&data.FuelTank,
		&data.FuelCalibrationCoefficients)
	if err != nil {
		return &data, err
	}
	return &data, nil
}
