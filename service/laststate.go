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

func getLastStateKey(vehicleID uint32) string {
	return fmt.Sprintf("vehicle:last_state:%d", vehicleID)
}

func SaveLastState(vehicleID uint32, state *model.LastState) error {
	key := getLastStateKey(vehicleID)

	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	redis := redist.GetRedis().Client
	return redis.Set(context.Background(), key, data, 0).Err()

}

func GetLastState(vehicleID uint32) *model.LastState {
	key := getLastStateKey(vehicleID)

	redis := redist.GetRedis().Client
	result, err := redis.Get(context.Background(), key).Result()
	if err != nil {
		return nil
	}

	var state model.LastState
	if err := json.Unmarshal([]byte(result), &state); err != nil {
		return nil
	}

	return &state
}

func EnsureLastState(vehicleID uint32, data *codec.CodecPayload) (*model.LastState, error) {
	if cached := GetLastState(vehicleID); cached != nil {
		return cached, nil
	}

	lastOdometer, err := repository.GetVehicleDataLastLog(vehicleID)
	if err == nil {
		state := &model.LastState{
			Latitude:  lastOdometer.Latitude,
			Longitude: lastOdometer.Longitude,
			Timestamp: lastOdometer.Timestamp,
			Odometer:  lastOdometer.Odometer,
		}
		_ = SaveLastState(vehicleID, state)
		return state, nil
	}

	if data != nil {
		state := &model.LastState{
			Latitude:  data.Latitude,
			Longitude: data.Longitude,
			Timestamp: data.Timestamp,
		}
		_ = SaveLastState(vehicleID, state)
		return state, nil
	}

	return nil, fmt.Errorf("no state available for vehicleID %d", vehicleID)
}