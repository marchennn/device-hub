package service

import (
	"device_hub_service/model"
	"device_hub_service/util/codec"
	HourMeter "device_hub_service/util/hourmeter"
	"fmt"
)

// maxHourMeterGapSeconds bounds how much elapsed time between two ON packets
// gets counted as engine-running time. A gap larger than this almost always
// means the device was disconnected (not that the engine ran unattended for
// that long), so the baseline is reset to now instead of accumulating the
// whole gap.
const maxHourMeterGapSeconds = 86400.0 // 24h

func processExcavatorHourMeter(vehicleID uint32, dt *codec.CodecPayload) {
	logDataGathering.Debug(fmt.Sprintf("[HM] Start process vehicleID=%d timestamp=%v", vehicleID, dt.Timestamp))

	currentOperateStatus := false
	if val, ok := dt.Avl_record["239"].(uint8); ok {
		currentOperateStatus = (val == 1)
	}
	logDataGathering.Debug(fmt.Sprintf("[HM] operate_status=%v", currentOperateStatus))

	lastStateHourMeter, err := EnsureLastStateHourMeter(vehicleID, dt, currentOperateStatus)
	if err != nil {
		logDataGathering.Warn(fmt.Sprintf("[HM] failed to ensure last hour meter state: %s", err))
		dt.HourMeter = 0
		return
	}

	logDataGathering.Debug(fmt.Sprintf("[HM] last state: ts=%v, hourMeter=%d, operateStatus=%v", lastStateHourMeter.Timestamp, lastStateHourMeter.HourMeter, lastStateHourMeter.OperateStatus))

	if !currentOperateStatus {
		dt.HourMeter = lastStateHourMeter.HourMeter
		return
	}

	// ON→ON: hitung selisih waktu
	timeDiff := dt.Timestamp.Sub(lastStateHourMeter.Timestamp).Seconds()
	logDataGathering.Debug(fmt.Sprintf("[HM] Δt = %.0f seconds", timeDiff))

	if timeDiff > maxHourMeterGapSeconds {
		logDataGathering.Warn(fmt.Sprintf("[HM] vehicleID=%d gap too large (%.0fs), resetting baseline without accumulating", vehicleID, timeDiff))
		dt.HourMeter = lastStateHourMeter.HourMeter
		saveHourMeterState(vehicleID, dt)
		return
	}

	newHM := HourMeter.HourMeter(
		lastStateHourMeter.Timestamp,
		dt.Timestamp,
		lastStateHourMeter.HourMeter,
	)

	increment := newHM - lastStateHourMeter.HourMeter
	logDataGathering.Debug(fmt.Sprintf("[HM] calculated increment = %d → new hourMeter = %d", increment, newHM))

	if increment <= 0 {
		dt.HourMeter = lastStateHourMeter.HourMeter
		return
	}

	dt.HourMeter = newHM
	saveHourMeterState(vehicleID, dt)
	logDataGathering.Info(fmt.Sprintf("[HM] vehicleID=%d saved new hour meter state (Δt=%.0fs, newHM=%d)", vehicleID, timeDiff, dt.HourMeter))
}

func saveHourMeterState(vehicleID uint32, dt *codec.CodecPayload) {
	newState := &model.VehicleLastStateHour{
		Latitude:      dt.Latitude,
		Longitude:     dt.Longitude,
		Timestamp:     dt.Timestamp,
		HourMeter:     dt.HourMeter,
		OperateStatus: true,
	}
	if err := SaveLastStateHourMeter(vehicleID, newState); err != nil {
		logDataGathering.Warn(fmt.Sprintf("[HM] failed to save hour meter state: %s", err))
	}
}
