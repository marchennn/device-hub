package service

import (
	"device_hub_service/model"
	"device_hub_service/repository"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
)

var logGeofence *slog.Logger = logger.GetLogger("service geofence")

// GetPendingGeofenceTasks returns the vehicle's PENDING geofence tasks in
// creation order.
func GetPendingGeofenceTasks(vehicleID uint32) ([]model.GeofenceTask, error) {
	return repository.GetPendingGeofenceTasks(vehicleID)
}

// HasPendingGeofenceControl reports whether the vehicle still has a geofence
// task awaiting delivery.
func HasPendingGeofenceControl(vehicleID uint32) bool {
	has, err := repository.HasPendingGeofenceTask(vehicleID)
	if err != nil {
		logGeofence.Warn(fmt.Sprintf("vehicle %d check pending geofence error : %s", vehicleID, err))
		return false
	}
	return has
}

// BuildGeofenceCommand encodes the task as a Codec12 command for the
// vehicle's device. Only Teltonika FMB920 is supported.
func BuildGeofenceCommand(t *model.GeofenceTask) ([]byte, error) {
	if t.Brand != "Teltonika" || t.Model != "FMB920" {
		return nil, fmt.Errorf("geofence not available for this device telemetry on vehicle %d", t.VehicleID)
	}
	return codec.GeofenceSetParam(t)
}

func MarkGeofenceSolved(t *model.GeofenceTask, attempts int) error {
	if err := repository.MarkGeofenceTaskSolved(t.ControlID, attempts); err != nil {
		return err
	}
	logGeofence.Info(fmt.Sprintf("vehicle %d geofence %d (slot %d) solved after %d attempt(s)", t.VehicleID, t.GeofenceID, *t.Slot, attempts))
	return nil
}

func MarkGeofenceFailed(t *model.GeofenceTask, attempts int, reason string) error {
	logGeofence.Warn(fmt.Sprintf("vehicle %d geofence %d failed after %d attempt(s): %s", t.VehicleID, t.GeofenceID, attempts, reason))
	return repository.MarkGeofenceTaskFailed(t.ControlID, attempts, reason)
}
