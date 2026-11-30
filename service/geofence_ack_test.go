package service

import (
	crcibm "device_hub_service/util/crc"
	"encoding/binary"
	"testing"
)

// testCodec12Frame creates a synthetic packet without a real tracker.
func testCodec12Frame(kind byte, body string) []byte {
	data := []byte{0x0C, 0x01, kind, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(data[3:7], uint32(len(body)))
	data = append(data, []byte(body)...)
	data = append(data, 0x01)

	frame := make([]byte, 8+len(data)+4)
	binary.BigEndian.PutUint32(frame[4:8], uint32(len(data)))
	copy(frame[8:], data)
	binary.BigEndian.PutUint32(
		frame[len(frame)-4:],
		uint32(crcibm.CRCCalculate(data)),
	)
	return frame
}

func TestGeofenceAckValidation(t *testing.T) {
	sent := testCodec12Frame(0x05, "setparam 20100:2;20101:3")

	cases := []struct {
		name, response string
		want           bool
	}{
		{"matching setparam", "New value 20100:2;20101:3", true},
		{"unrelated response", "unrelated response", false},
		{"warning response", "WARNING: Not supported Param ID or Value detected", false},
		{"wrong parameter", "New value 20100:2;20101:2", false},
		{"other command reply", "DOUT1:1", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := ValidateGeofenceAck(
				testCodec12Frame(0x06, tc.response), sent,
			)
			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if ok != tc.want {
				t.Fatalf("accepted=%v, want %v", ok, tc.want)
			}
		})
	}
}

func TestGeofenceAckRejectsBadCRC(t *testing.T) {
	sent := testCodec12Frame(0x05, "setparam 20100:2")
	reply := testCodec12Frame(0x06, "New value 20100:2")

	reply[len(reply)-1] ^= 0xFF
	ok, err := ValidateGeofenceAck(reply, sent)
	if err == nil || ok {
		t.Fatalf("invalid CRC was accepted: ok=%v, err=%v", ok, err)
	}
}

// TestGeofenceAckAcceptsTrailingSemicolon verifies a valid response variant.
func TestGeofenceAckAcceptsTrailingSemicolon(t *testing.T) {
	command := testCodec12Frame(
		0x05,
		"setparam 20100:2;20101:3",
	)

	response := testCodec12Frame(
		0x06,
		"New value 20100:2;20101:3;",
	)

	ok, err := ValidateGeofenceAck(response, command)
	if err != nil {
		t.Fatal(err)
	}

	if !ok {
		t.Fatal("Valid geofence ACK with trailing semicolon rejected")
	}
}
