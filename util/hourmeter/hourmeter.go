package hourmeter

import "time"

// HourMeter menghitung total durasi operasi (dalam detik)
func HourMeter(lastTimestamp, currentTimestamp time.Time, lastHourMeter uint32) uint32 {
	
	//  if timestamps are the same or current is before last, return last hour meter
	if !currentTimestamp.After(lastTimestamp) {
		return lastHourMeter
	}

	// calculate time difference in seconds
	diff := currentTimestamp.Sub(lastTimestamp).Seconds()

	return lastHourMeter + uint32(diff)
}
