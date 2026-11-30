package repository

import (
	"context"
	"device_hub_service/database"
	"device_hub_service/model"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// GetPendingGeofenceTasks returns the vehicle's PENDING geofence tasks,
// oldest first, so they are delivered in the order BE created them.
func GetPendingGeofenceTasks(vehicleID uint32) ([]model.GeofenceTask, error) {
	db := database.GetDBCreds().Pool
	rows, err := db.Query(context.Background(), `
		SELECT vcs.id, vcs.vehicle_id, g.id, g.name, g.shape, g.slot::int,
			g.center_latitude::float8, g.center_longitude::float8, g.radius_meter,
			g.latitude_1::float8, g.longitude_1::float8, g.latitude_2::float8, g.longitude_2::float8,
			dm.brand, dm.model
		FROM vehicle_control_statuses AS vcs
		INNER JOIN geofences AS g ON g.id=vcs.geofence_id
		INNER JOIN devices AS dev ON dev.vehicle_id=vcs.vehicle_id
		INNER JOIN device_models AS dm ON dm.id=dev.device_model_id
		WHERE vcs.vehicle_id=$1 AND vcs.type='GEOFENCE' AND vcs.status='PENDING'
		ORDER BY vcs.id ASC
	`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.GeofenceTask
	for rows.Next() {
		var t model.GeofenceTask
		if err := rows.Scan(&t.ControlID, &t.VehicleID, &t.GeofenceID, &t.Name, &t.Shape, &t.Slot,
			&t.CenterLatitude, &t.CenterLongitude, &t.RadiusMeter,
			&t.Latitude1, &t.Longitude1, &t.Latitude2, &t.Longitude2,
			&t.Brand, &t.Model); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Release the result set before performing another database query.
	rows.Close()

	if err := validatePendingTaskResult(
		vehicleID, len(tasks), HasPendingGeofenceTask,
	); err != nil {
		return nil, err
	}
	return tasks, nil
}

func HasPendingGeofenceTask(vehicleID uint32) (bool, error) {
	db := database.GetDBCreds().Pool
	var exists bool
	err := db.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1 FROM vehicle_control_statuses
			WHERE vehicle_id=$1 AND type='GEOFENCE' AND status='PENDING'
		)`, vehicleID).Scan(&exists)
	return exists, err
}

// MarkGeofenceTaskSolved flips the task to SOLVED. attempts is the number of
// sends made in this delivery cycle and is added to the stored counter.
func MarkGeofenceTaskSolved(controlID int64, attempts int) error {
	db := database.GetDBCreds().Pool
	tag, err := db.Exec(context.Background(), `
		UPDATE vehicle_control_statuses
		SET status='SOLVED', attempts=attempts+$2, last_error=NULL, solved_at=now(), updated_at=now()
		WHERE id=$1`, controlID, attempts)
	if err != nil {
		return err
	}
	return requireOneGeofenceRow(controlID, tag.RowsAffected())
}

// MarkGeofenceTaskFailed flips the task to FAILED and records why.
func MarkGeofenceTaskFailed(controlID int64, attempts int, lastError string) error {
	db := database.GetDBCreds().Pool
	tag, err := db.Exec(context.Background(), `
		UPDATE vehicle_control_statuses
		SET status='FAILED', attempts=attempts+$2, last_error=$3, updated_at=now()
		WHERE id=$1`, controlID, attempts, lastError)
	if err != nil {
		return err
	}
	return requireOneGeofenceRow(controlID, tag.RowsAffected())
}

// GetGeofenceIDBySlot maps a device slot back to the geofence row. Returns
// nil when the slot is not in the DB.
func GetGeofenceIDBySlot(vehicleID uint32, slot int32) (*int32, error) {
	db := database.GetDBCreds().Pool
	var id int32
	err := db.QueryRow(context.Background(),
		`SELECT id FROM geofences WHERE vehicle_id=$1 AND slot=$2`, vehicleID, slot).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// validatePendingTaskResult detects pending tasks hidden by SQL joins.
func validatePendingTaskResult(
	vehicleID uint32,
	taskCount int,
	hasPending func(uint32) (bool, error),
) error {
	if taskCount > 0 {
		return nil
	}

	exists, err := hasPending(vehicleID)
	if err != nil {
		return fmt.Errorf("check pending geofence: %w", err)
	}
	if exists {
		return fmt.Errorf(
			"vehicle %d has PENDING geofence tasks but detail query returned zero rows; check geofence and device joins",
			vehicleID,
		)
	}
	return nil
}

// requireOneGeofenceRow checks whether a control task was updated.
func requireOneGeofenceRow(controlID int64, affected int64) error {
	if affected != 1 {
		return fmt.Errorf(
			"geofence control %d: expected 1 updated row, got %d",
			controlID, affected,
		)
	}
	return nil
}
