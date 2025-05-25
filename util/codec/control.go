package codec

import (
	crcibm "device_hub_service/util/crc"
	"encoding/binary"
)

// Codec12
func DioOutput(pin uint8, output bool, controlPin []byte) ([]byte, error) {
	if output {
		controlPin[11-pin] = '1'
	} else {
		controlPin[11-pin] = '0'
	}
	sizePayloadBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(sizePayloadBytes, uint32(len(controlPin)))
	payload := append([]byte{0x0C, 0x01, 0x05}, sizePayloadBytes...)
	payload = append(payload, controlPin...)
	payload = append(payload, 0x01)

	crc := crcibm.CRCCalculate(payload)
	crcBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(crcBytes, uint32(crc))

	payloadSizeBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(payloadSizeBytes, uint32(len(payload)))

	packetData := append([]byte{0, 0, 0, 0}, payloadSizeBytes...)
	packetData = append(packetData, payload...)
	packetData = append(packetData, crcBytes...)
	return packetData, nil
}
