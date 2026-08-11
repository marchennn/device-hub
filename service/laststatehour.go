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

// InvalidateLastStateHourMeter drops the cached last-state for vehicleID so
// the next telemetry packet falls back to GetLastStateHourMeterDB and picks
// up whatever value was last written to the DB (e.g. a manual correction
// made from the front end). Deleting a missing key is a no-op, so this is
// safe to call even if nothing was cached.
func InvalidateLastStateHourMeter(vehicleID uint32) error {
	key := getLastStateHourKey(vehicleID)
	redis := redist.GetRedis().Client
	return redis.Del(context.Background(), key).Err()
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

func EnsureLastStateHourMeter(vehicleID uint32, data *codec.CodecPayload, currentOperateStatus bool) (*model.VehicleLastStateHour, error) {
	var lastState *model.VehicleLastStateHour

	if cached := GetLastStateHourMeter(vehicleID); cached != nil {
		lastState = cached
	} else {
		lastHourMeter, err := GetLastStateHourMeterDB(vehicleID)
		if err != nil {
			return nil, err
		}
		if data == nil {
			return nil, fmt.Errorf("no state available for vehicleID %d", vehicleID)
		}
		lastState = &model.VehicleLastStateHour{
			Latitude:      data.Latitude,
			Longitude:     data.Longitude,
			Timestamp:     data.Timestamp,
			HourMeter:     lastHourMeter,
			OperateStatus: false,
		}
		_ = SaveLastStateHourMeter(vehicleID, lastState)
	}

	if !currentOperateStatus {
		// Mesin mati: simpan state dengan operate=false
		newState := &model.VehicleLastStateHour{
			Latitude:      data.Latitude,
			Longitude:     data.Longitude,
			Timestamp:     data.Timestamp,
			HourMeter:     lastState.HourMeter,
			OperateStatus: false,
		}
		_ = SaveLastStateHourMeter(vehicleID, newState)
		return newState, nil
	}

	if !lastState.OperateStatus {
		// Transisi OFF→ON: reset baseline timestamp, hourmeter tetap
		newState := &model.VehicleLastStateHour{
			Latitude:      data.Latitude,
			Longitude:     data.Longitude,
			Timestamp:     data.Timestamp,
			HourMeter:     lastState.HourMeter,
			OperateStatus: true,
		}
		_ = SaveLastStateHourMeter(vehicleID, newState)
		return newState, nil
	}

	// ON→ON: kembalikan state lama, biarkan caller hitung diff
	return lastState, nil
}
