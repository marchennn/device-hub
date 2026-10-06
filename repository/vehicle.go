package repository

import (
	"context"
	"device_hub_service/database"
	"device_hub_service/model"
)

func GetVehicleDataCalculation(vehicleID uint32) (*model.VehicleInfo, error) {
	db := database.GetDBCreds().Pool
	data := model.VehicleInfo{}
	err := db.QueryRow(context.Background(), `
		SELECT vm.vehicle_type, vg.speed_minimum_threshold, vg.hourmeter, vm.fuel_tank, vf.fuel_calibration_coefficients,
			EXISTS (SELECT 1 FROM vehicle_features vft WHERE vft.vehicle_id=veh.id AND vft.feature_id=$2) AS has_obd
		FROM vehicles AS veh
		INNER JOIN vehicle_models AS vm ON vm.id=veh.vehicle_model_id
		INNER JOIN vehicle_fuel_coefficients AS vf ON vf.vehicle_id=veh.id
		INNER JOIN vehicle_gis_coefficients AS vg ON vg.vehicle_id=veh.id
		WHERE veh.id=$1
		LIMIT 1
	`, vehicleID, model.FeatureIDOBD).Scan(&data.VehicleType,
		&data.SpeedMinimumThreshold,
		&data.HourMeter,
		&data.FuelTank,
		&data.FuelCalibrationCoefficients,
		&data.HasOBD)
	if err != nil {
		return &data, err
	}
	return &data, nil
}

func GetVehicleDataStarter(vehicleID uint32) (model.VehicleStareterInfo, error) {
	db := database.GetDBCreds().Pool
	data := model.VehicleStareterInfo{}
	err := db.QueryRow(context.Background(), `SELECT vs.control_starter, dm.model, dm.brand,vs.created_at
		FROM vehicle_starter_controls as vs
		INNER JOIN vehicles as veh ON veh.id=vs.vehicle_id
		INNER JOIN devices as dev ON dev.vehicle_id=veh.id
		INNER JOIN device_models as dm ON dm.id=dev.device_model_id
		WHERE vs.vehicle_id=$1
		ORDER BY vs.created_at DESC
		LIMIT 1
		`, vehicleID).Scan(&data.ControlStarter,
		&data.Model,
		&data.Brand,
		&data.CreatedAt,
	)
	if err != nil {
		return data, err
	}
	return data, nil

}

func PutVehicleDataStarter(vehicleStarterUpdate *model.VehicleStareterUpdate) error {
	db := database.GetDBCreds().Pool
	_, err := db.Exec(context.Background(), `UPDATE vehicle_starter_controls
		SET control_starter=$1, updated_at=$2
		WHERE vehicle_id=$3 AND created_at=$4`,
		vehicleStarterUpdate.ControlStarter,
		vehicleStarterUpdate.UpdatedAt,
		vehicleStarterUpdate.VehicleID,
		vehicleStarterUpdate.CreatedAt)
	return err
}
