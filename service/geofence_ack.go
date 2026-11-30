package service

import (
	"device_hub_service/util/codec"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

// ValidateGeofenceAck accepts only a response confirming
// the exact setparam values sent to the tracker.
func ValidateGeofenceAck(frame, command []byte) (bool, error) {
	if len(command) < 20 || command[8] != codec.CODECID || command[10] != 0x05 {
		return false, errors.New("invalid geofence command frame")
	}

	commandSize := int(binary.BigEndian.Uint32(command[11:15]))
	if commandSize != len(command)-20 {
		return false, errors.New("invalid geofence command size")
	}

	sent := string(command[15 : 15+commandSize])
	if !strings.HasPrefix(sent, "setparam ") {
		return false, errors.New("geofence command is not setparam")
	}

	result, err := codec.ParsingResponseStarter(frame)
	if err != nil {
		return false, fmt.Errorf("parse geofence response: %w", err)
	}
	if result.ResponseType != codec.CODECTYPE {
		return false, nil
	}

	if len(frame) < 20 {
		return false, errors.New("short geofence response frame")
	}
	responseSize := int(binary.BigEndian.Uint32(frame[11:15]))
	if responseSize != len(frame)-20 {
		return false, errors.New("invalid geofence response size")
	}

	response := strings.TrimSuffix(strings.TrimSpace(string(frame[15:15+responseSize])), ";")
	expected := "New value " + strings.TrimPrefix(sent, "setparam ")

	return response == expected, nil
}
