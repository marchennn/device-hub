package repository

import (
	"context"
	"device_hub_service/database"
	"errors"
)

func GetVehicleIDByIMEI(imei string) (uint32, error) {
	db := database.GetDBCreds()
	ctx := context.Background()
	var vehicleId uint32
	query := `SELECT ve.id
	FROM device_identifiers AS di
	INNER JOIN devices AS de ON di.device_id=de.id
	INNER JOIN vehicles AS ve ON de.vehicle_id=ve.id
	WHERE di.identifier_type='IMEI' AND di.value=$1
	LIMIT 1`
	err := db.Pool.QueryRow(ctx, query, imei).Scan(&vehicleId)
	if err != nil {
		if errors.Is(errors.New("no rows in result set"), err) {
			return vehicleId, nil
		}
		return vehicleId, err
	}
	return vehicleId, nil
}
