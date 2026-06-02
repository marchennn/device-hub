package service

import (
	"device_hub_service/model"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"errors"
	"fmt"
	"log/slog"
)

var (
	logStarter *slog.Logger = logger.GetLogger("service starter")
)

func ControlStarter(vehicleID *uint32) ([]byte, *model.VehicleStareterUpdate, error) {
	var response []byte
	var vehicleStarterUpdate *model.VehicleStareterUpdate
	starterInfo, err := repository.GetVehicleDataStarter(*vehicleID)
	if err != nil {
		return response, vehicleStarterUpdate, err
	}
	if starterInfo.Brand == "Teltonika" && starterInfo.Model == "FMB920" {
		controlPin := []byte("setdigout ?")
		switch starterInfo.ControlStarter {
		case "PROCESS_ON":
			response, err = codec.DioOutput(1, false, controlPin)
		case "PROCESS_OFF":
			response, err = codec.DioOutput(1, true, controlPin)
		default:
			err = errors.New("there are no process request")
			return response, vehicleStarterUpdate, err
		}
		if err != nil {
			return response, vehicleStarterUpdate, err
		}

		var controlStarterUpdate model.ControlStarter
		switch starterInfo.ControlStarter {
		case "PROCESS_ON":
			controlStarterUpdate = "UPDATED_ON"
		case "PROCESS_OFF":
			controlStarterUpdate = "UPDATED_OFF"
		}
		vehicleStarterUpdate = &model.VehicleStareterUpdate{
			VehicleID:      *vehicleID,
			CreatedAt:      starterInfo.CreatedAt,
			ControlStarter: controlStarterUpdate,
		}
		return response, vehicleStarterUpdate, nil
	}
	return response, vehicleStarterUpdate, fmt.Errorf("control starter not available for this device telemetry on vehicle %d", *vehicleID)
}

func UpdateStarter(vehicleStarterUpdate *model.VehicleStareterUpdate) error {
	logStarter.Info(fmt.Sprintf("Update Control Status : %v", *vehicleStarterUpdate))
	err := repository.PutVehicleDataStarter(vehicleStarterUpdate)
	if err != nil {
		return err
	}
	BroadcastPayload("vehicle1.starter", "status_process", vehicleStarterUpdate)
	return nil
}

func ValidatorResponse(payload []byte) (bool, error) {
	result, err := codec.ParsingResponseStarter(payload)
	if err != nil {
		return false, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ResponseType == codec.CODECTYPE {
		return true, nil
	}

	return false, nil
}
