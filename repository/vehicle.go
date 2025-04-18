package repository

import (
	"context"
	"device_hub_service/database"
	"device_hub_service/model"
)

func GetVehicleDataCalculation(imei string) (*model.VehicleDataCalculationInfo, error) {
	db := database.GetDBCreds()
	data := model.VehicleDataCalculationInfo{}
	err := db.Pool.QueryRow(context.Background(), `
		SELECT veh.id, veh.type, lyt.speed_minimum_threshold, lyt.fuel_capacity,lyt.fuel_calibration_coefficients
		FROM vehicles as veh
		INNER JOIN devices as dev ON dev.id = veh.device_id
		INNER JOIN devices_analytics as lyt ON lyt.vehicle_id = veh.id
		WHERE dev.imei = $1
		LIMIT 1
	`, imei).Scan(&data.VehicleId,
		&data.VehicleType,
		&data.SpeedThresshold,
		&data.FuelCapacity,
		&data.FuelCalibrationCoefficients)
	if err != nil {
		return &data, err
	}
	return &data, nil
}
