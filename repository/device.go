package repository

import (
	"context"
	"device_hub_service/database"
	"errors"
)

func CheckDeviceExist(imei string) (bool, error) {
	db := database.GetDBCreds()
	ctx := context.Background()
	var exist int
	err := db.Pool.QueryRow(ctx, "SELECT 1 FROM devices WHERE imei=$1 LIMIT 1", imei).Scan(&exist)
	if err != nil {
		if errors.Is(errors.New("no rows in result set"), err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
