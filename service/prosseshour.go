package service

import (
	"device_hub_service/model"
	"device_hub_service/util/codec"
	HourMeter "device_hub_service/util/hourmeter"
	"fmt"
)

func processExcavatorHourMeter(vehicleID uint32, dt *codec.CodecPayload) {
	logDataGathering.Debug(fmt.Sprintf("[HM] Start process vehicleID=%d timestamp=%v", vehicleID, dt.Timestamp))

	lastStateHourMeter, err := EnsureLastStateHourMeter(vehicleID, dt)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("[HM] failed to ensure last hour meter state: %s", err))
		dt.HourMeter = 0
		return
	}

	logDataGathering.Debug(fmt.Sprintf("[HM] last state: ts=%v, hourMeter=%d", lastStateHourMeter.Timestamp, lastStateHourMeter.HourMeter))

	// --- Check operate status
	operateStatus := false
	if val, ok := dt.Avl_record["239"].(uint8); ok {
		operateStatus = (val == 1)
	}
	logDataGathering.Debug(fmt.Sprintf("[HM] operate_status=%v", operateStatus))

	if !operateStatus {
		dt.HourMeter = lastStateHourMeter.HourMeter
		return
	}

	// --- Calculate time difference
	timeDiff := dt.Timestamp.Sub(lastStateHourMeter.Timestamp).Seconds()
	logDataGathering.Debug(fmt.Sprintf("[HM] Δt = %.0f seconds", timeDiff))

	// --- Calculate new hour meter
	newHM := HourMeter.HourMeter(
		lastStateHourMeter.Timestamp,
		dt.Timestamp,
		lastStateHourMeter.HourMeter,
	)

	increment := newHM - lastStateHourMeter.HourMeter
	dt.HourMeter = newHM

	logDataGathering.Debug(fmt.Sprintf("[HM] calculated increment = %d → new hourMeter = %d", increment, newHM))

	if increment <= 0 {
		dt.HourMeter = lastStateHourMeter.HourMeter
		return
	}

	newStateHourMeter := &model.VehicleLastStateHour{
		Latitude:  dt.Latitude,
		Longitude: dt.Longitude,
		Timestamp: dt.Timestamp,
		HourMeter: dt.HourMeter,
	}

	if err := SaveLastStateHourMeter(vehicleID, newStateHourMeter); err != nil {
		logDataGathering.Warn(fmt.Sprintf("[HM] failed to save hour meter state: %s", err))
	} else {
		logDataGathering.Info(fmt.Sprintf("[HM] vehicleID=%d saved new hour meter state (Δt=%.0fs, newHM=%d)", vehicleID, timeDiff, dt.HourMeter))
	}
}
