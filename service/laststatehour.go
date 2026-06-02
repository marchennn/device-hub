package service

import (
	"context"
	"device_hub_service/model"
	"device_hub_service/redist"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"encoding/json"
	"fmt"
)

func getLastStateHourKey(vehicleID uint32) string {
	return fmt.Sprintf("vehicle:last_state_hour:%d", vehicleID)
}
func SaveLastStateHourMeter(vehicleID uint32, state *model.VehicleLastStateHour) error {
	key := getLastStateHourKey(vehicleID)

	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	redis := redist.GetRedis().Client
	return redis.Set(context.Background(), key, data, 0).Err()
}

func GetLastStateHourMeter(vehicleID uint32) *model.VehicleLastStateHour {
	key := getLastStateHourKey(vehicleID)

	redis := redist.GetRedis().Client
	result, err := redis.Get(context.Background(), key).Result()
	if err != nil {
		return nil
	}

	var state model.VehicleLastStateHour
	if err := json.Unmarshal([]byte(result), &state); err != nil {
		return nil
	}

	return &state
}

func GetLastStateHourMeterDB(vehicleID uint32) (uint32, error) {
	vehicleInfo, err := repository.GetVehicleDataCalculation(vehicleID)
	if err != nil {
		return 0, err
	}

	if vehicleInfo == nil {
		return 0, fmt.Errorf("vehicle info not found")
	}

	return vehicleInfo.HourMeter, nil
}

func EnsureLastStateHourMeter(vehicleID uint32, data *codec.CodecPayload) (*model.VehicleLastStateHour, error) {
	if cached := GetLastStateHourMeter(vehicleID); cached != nil {
		return cached, nil
	}

	lastHourMeter, err := GetLastStateHourMeterDB(vehicleID)
	if err != nil {
		return nil, err
	}

	if data != nil {
		hour_meter := &model.VehicleLastStateHour{
			Latitude:  data.Latitude,
			Longitude: data.Longitude,
			Timestamp: data.Timestamp,
			HourMeter: lastHourMeter,
		}
		_ = SaveLastStateHourMeter(vehicleID, hour_meter)
		return hour_meter, nil
	}

	return nil, fmt.Errorf("no state available for vehicleID %d", vehicleID)
}
