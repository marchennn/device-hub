package controller

import (
	"device_hub_service/model"
	"device_hub_service/service"
	"device_hub_service/util/codec"
	"errors"
	"fmt"
	"net"
	"time"
)

const geofenceMaxAttempts = 5

// deliverGeofenceControl sends the vehicle's PENDING geofence tasks over
// conn, one row at a time in creation order. Each row gets up to
// geofenceMaxAttempts sends within this cycle and is marked SOLVED on a
// valid ACK or FAILED after the last attempt. A FAILED row stops the cycle
// (the device is likely unresponsive); the rest stay PENDING for the next
// poll/trigger. No-op when nothing is pending.
func deliverGeofenceControl(conn net.Conn, vehicleID uint32) {
	tasks, err := service.GetPendingGeofenceTasks(vehicleID)
	if err != nil {
		logCodec.Warn(fmt.Sprintf("vehicle %d get pending geofence error: %s", vehicleID, err))
		return
	}

	for i := range tasks {
		task := &tasks[i]

		command, err := service.BuildGeofenceCommand(task)
		if errors.Is(err, codec.ErrGeofenceParamsUnknown) {
			// Slot's parameter IDs not known yet: keep the task PENDING,
			// don't burn it, and move on to the next one.
			logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d left pending: %s", vehicleID, task.GeofenceID, err))
			continue
		}
		if err != nil {
			// Task data (or device) can never be encoded: retrying won't help.
			markGeofenceFailed(task, 0, err.Error())
			continue
		}

		if !sendGeofence(conn, task, command) {
			return
		}
	}
}

// sendGeofence runs the send/ACK retry loop for one task and records the
// outcome. Returns false if the task failed and the cycle should stop.
func sendGeofence(conn net.Conn, task *model.GeofenceTask, command []byte) bool {
	lastErr := "no valid ACK received"
	for attempt := 1; attempt <= geofenceMaxAttempts; attempt++ {
		conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err := conn.Write(command); err != nil {
			lastErr = fmt.Sprintf("send error: %s", err)
			logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d %s", task.VehicleID, task.GeofenceID, lastErr))
			continue
		}

		packet, err := readOnePacket(conn, 30*time.Second)
		if err != nil {
			lastErr = fmt.Sprintf("read error: %s", err)
			logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d %s", task.VehicleID, task.GeofenceID, lastErr))
			continue
		}

		ok, err := service.ValidateGeofenceAck(packet, command)
		if err != nil {
			lastErr = fmt.Sprintf("parse response error: %s", err)
			logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d %s", task.VehicleID, task.GeofenceID, lastErr))
			continue
		}
		if !ok {
			lastErr = "invalid ACK response"
			logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d %s", task.VehicleID, task.GeofenceID, lastErr))
			continue
		}

		if err := service.MarkGeofenceSolved(task, attempt); err != nil {
			logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d update solved error: %s", task.VehicleID, task.GeofenceID, err))
			return false
		}
		return true
	}

	markGeofenceFailed(task, geofenceMaxAttempts, lastErr)
	return false
}

func markGeofenceFailed(task *model.GeofenceTask, attempts int, reason string) {
	if err := service.MarkGeofenceFailed(task, attempts, reason); err != nil {
		logCodec.Warn(fmt.Sprintf("vehicle %d geofence %d update failed error: %s", task.VehicleID, task.GeofenceID, err))
	}
}
