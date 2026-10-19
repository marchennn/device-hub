package codec

import (
	"bytes"
	crcibm "device_hub_service/util/crc"
	"encoding/binary"
	"errors"
	"fmt"
)

// Codec12
func DioOutput(pin uint8, output bool, controlPin []byte) ([]byte, error) {
	if output {
		controlPin[11-pin] = '1'
	} else {
		controlPin[11-pin] = '0'
	}
	return buildCodec12Command(controlPin), nil
}

// buildCodec12Command wraps a text command into a Codec12 command frame
// (type 0x05): preamble, length, payload, CRC.
func buildCodec12Command(command []byte) []byte {
	sizePayloadBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(sizePayloadBytes, uint32(len(command)))
	payload := append([]byte{0x0C, 0x01, 0x05}, sizePayloadBytes...)
	payload = append(payload, command...)
	payload = append(payload, 0x01)

	crc := crcibm.CRCCalculate(payload)
	crcBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(crcBytes, uint32(crc))

	payloadSizeBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(payloadSizeBytes, uint32(len(payload)))

	packetData := append([]byte{0, 0, 0, 0}, payloadSizeBytes...)
	packetData = append(packetData, payload...)
	packetData = append(packetData, crcBytes...)
	return packetData
}

// Response Codec 12
func ParsingResponseStarter(dataPayload []byte) (*CodecData, error) {
	result := new(CodecData)

	if len(dataPayload) < 15 || !bytes.Equal(dataPayload[:4], []byte{0, 0, 0, 0}) {
		return result, errors.New("not codec")
	}

	if binary.BigEndian.Uint32(dataPayload[4:8]) != uint32(len(dataPayload)-12) {
		return result, errors.New("total byte length is not match")
	}

	dataCrc := binary.BigEndian.Uint16(dataPayload[len(dataPayload)-2:])
	if !crcibm.CRCChecker(dataPayload[8:len(dataPayload)-4], dataCrc) {
		return result, errors.New("crc is not match")
	}

	result.CodecID = dataPayload[8]
	if result.CodecID != CODECID {
		return result, errors.New("invalid codec ID")
	}

	result.TotalPacketData = dataPayload[9]
	if result.TotalPacketData != 1 || result.TotalPacketData != dataPayload[len(dataPayload)-5] {
		return result, errors.New("total data in payload are not match")
	}

	result.ResponseType = dataPayload[10]
	if result.ResponseType != 0x06 && result.ResponseType != 0x05 {
		return result, fmt.Errorf("invalid response type: 0x%X", result.ResponseType)
	}

	result.TotalPacketData = dataPayload[11]
	if len(dataPayload) < 16 {
		return result, errors.New("payload too short to read command size")
	}

	return result, nil
}
