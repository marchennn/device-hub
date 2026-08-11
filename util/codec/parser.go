package codec

import (
	"bytes"
	"device_hub_service/model"
	crcibm "device_hub_service/util/crc"
	"encoding/binary"
	"errors"
	"math/big"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

// OBD (II) AVL IDs, per Teltonika's documented OBD element list:
// https://wiki.teltonika-gps.com/view/Teltonika_Data_Sending_Parameters_ID
//
// TODO: only the AVL IDs below are backed by Teltonika's standard OBD (II)
// element list. The remaining trackerv2_dev.vehicle_obd_raw columns — dtc,
// oil_pressure, engine_hour_total, vehicle_odometer_reading, fuel_used_today,
// average_fuel_consumption, calculated_instant_fuel_consumption,
// commanded_boost_pressure_a/b, boost_pressure_sensor_a/b,
// transmission_actual_gear, relative_accelerator_pedal_position,
// exhaust_pressure_sensor_bank_1/2, exhaust_gas_temperature_bank_*_sensor_*,
// def_tank_temperature, def_tank_level, dpf_gpf_soot,
// dpf_regenerative_in_progress, nox_sensor_concentration_bank_1_sensor_* —
// are not part of that standard list; they look like device/firmware
// specific truck-CAN elements. Their AVL IDs are unconfirmed, so
// ParseOBDData leaves those fields at zero value until the correct IDs are
// supplied.
const (
	avlOBDNumberOfDTCs         = "30"
	avlOBDEngineLoad           = "31"
	avlOBDEngineCoolantTemp    = "32"
	avlOBDFuelPressure         = "34"
	avlOBDEngineRPM            = "36"
	avlOBDIntakeAirTemp        = "39"
	avlOBDFuelLevel            = "48"
	avlOBDControlModuleVoltage = "51"
	avlOBDEngineOilTemp        = "58"
	avlOBDEngineFuelRate       = "60"
)

// ParseOBDData extracts the known OBD (II) AVL elements out of a decoded
// Codec8/8E AVL record into model.VehicleOBDLogsRawPayload. It returns nil
// when the record carries none of the known OBD AVL IDs, so callers can skip
// storing/broadcasting OBD data for packets that don't include any.
func ParseOBDData(avlRecord map[string]interface{}) *model.VehicleOBDLogsRawPayload {
	obd := new(model.VehicleOBDLogsRawPayload)
	found := false

	if val, ok := avlRecord[avlOBDEngineLoad].(uint8); ok {
		obd.CalculatedEngineLoadValue = decimal.NewFromInt(int64(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDEngineCoolantTemp].(uint8); ok {
		obd.EngineCoolantTemperature = int16(int8(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDFuelPressure].(uint16); ok {
		obd.FuelPressure = decimal.NewFromInt(int64(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDEngineRPM].(uint16); ok {
		obd.EngineRPM = val
		found = true
	}
	if val, ok := avlRecord[avlOBDIntakeAirTemp].(uint8); ok {
		obd.IntakeAirTemperature = int16(int8(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDFuelLevel].(uint8); ok {
		obd.FuelLevelPercent = decimal.NewFromInt(int64(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDControlModuleVoltage].(uint16); ok {
		obd.OBDModuleVoltage = decimal.NewFromInt(int64(val)).Div(decimal.NewFromInt(1000))
		found = true
	}
	if val, ok := avlRecord[avlOBDEngineOilTemp].(uint8); ok {
		obd.OilTemperature = int16(int8(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDEngineFuelRate].(uint16); ok {
		obd.CalculatedInstantFuelRate = decimal.NewFromInt(int64(val)).Div(decimal.NewFromInt(100))
		found = true
	}

	if !found {
		return nil
	}
	return obd
}

func ParsingImei(dataPayload []byte) (string, error) {
	var imei string
	dataSize := binary.BigEndian.Uint16(dataPayload[0:2])
	imeiSize := uint16(len(dataPayload[2:]))
	if dataSize != imeiSize {
		return imei, errors.New("not data imei")
	}
	imei = string(dataPayload[2:])

	return string(imei), nil
}

func ParsingPayload(dataPayload []byte) (*CodecData, error) {
	result := new(CodecData)
	if len(dataPayload) < 15 || !bytes.Equal(dataPayload[:4], []byte{0, 0, 0, 0}) {
		return result, errors.New("not codec8 or codec8ext")
	}
	if binary.BigEndian.Uint32(dataPayload[4:8]) != uint32(len(dataPayload)-12) {
		return result, errors.New("total byte length is not match")
	}
	dataCrc := binary.BigEndian.Uint16(dataPayload[len(dataPayload)-2:])
	if !crcibm.CRCChecker(dataPayload[8:len(dataPayload)-4], dataCrc) {
		return result, errors.New("crc is not match")
	}
	switch dataPayload[8] {
	case CODEC8:
		result.CodecType = CODEC8
	case CODEC8EXT:
		result.CodecType = CODEC8EXT
	default:
		return result, errors.New("not codec8 or codec8ext")
	}
	result.TotalPacketData = dataPayload[9]
	if result.TotalPacketData != dataPayload[len(dataPayload)-5] {
		return result, errors.New("total data in payload are not match")
	}
	var idx uint16 = 10
	if result.CodecType == CODEC8 {
		for range result.TotalPacketData {
			var resData CodecPayload
			timestamp := int64(binary.BigEndian.Uint64(dataPayload[idx:idx+8]) / 1000)
			resData.Timestamp = time.Unix(timestamp, 0).UTC()
			idx += 8
			resData.Priority = dataPayload[idx]
			idx += 1
			rawLongitude := int32(binary.BigEndian.Uint32(dataPayload[idx : idx+4]))
			resData.Longitude = decimal.NewFromInt(int64(rawLongitude)).Div(decimal.NewFromInt(1e7)).Round(6)
			idx += 4
			rawLatitude := int32(binary.BigEndian.Uint32(dataPayload[idx : idx+4]))
			resData.Latitude = decimal.NewFromInt(int64(rawLatitude)).Div(decimal.NewFromInt(1e7)).Round(6)
			idx += 4
			resData.Altitude = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Angle = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Satelites = dataPayload[idx]
			idx += 1
			resData.Speed = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Event_io_id = uint16(dataPayload[idx])
			idx += 1
			resData.Total_avl_record = uint16(dataPayload[idx])
			idx += 1
			iter := dataPayload[idx]
			resData.Avl_record = make(map[string]any)
			resData.Avl_record["n1_avl"] = iter
			idx += 1
			for range iter {
				resData.Avl_record[strconv.Itoa(int(dataPayload[idx]))] = dataPayload[idx+1]
				idx += 2
			}
			iter = dataPayload[idx]
			resData.Avl_record["n2_avl"] = iter
			idx += 1
			for range iter {
				resData.Avl_record[strconv.Itoa(int(dataPayload[idx]))] = binary.BigEndian.Uint16(dataPayload[idx+1 : idx+3])
				idx += 3
			}
			iter = dataPayload[idx]
			resData.Avl_record["n4_avl"] = iter
			idx += 1
			for range iter {
				resData.Avl_record[strconv.Itoa(int(dataPayload[idx]))] = binary.BigEndian.Uint32(dataPayload[idx+1 : idx+5])
				idx += 5
			}
			iter = dataPayload[idx]
			resData.Avl_record["n8_avl"] = iter
			idx += 1
			for range iter {
				resData.Avl_record[strconv.Itoa(int(dataPayload[idx]))] = binary.BigEndian.Uint64(dataPayload[idx+1 : idx+9])
				idx += 9
			}
			result.Payload = append(result.Payload, resData)
		}
	} else if result.CodecType == CODEC8EXT {
		for range result.TotalPacketData {
			var resData CodecPayload
			timestamp := int64(binary.BigEndian.Uint64(dataPayload[idx:idx+8]) / 1000)
			resData.Timestamp = time.Unix(timestamp, 0).UTC()
			idx += 8
			resData.Priority = dataPayload[idx]
			idx += 1
			rawLongitude := int32(binary.BigEndian.Uint32(dataPayload[idx : idx+4]))
			resData.Longitude = decimal.NewFromInt(int64(rawLongitude)).Div(decimal.NewFromInt(1e7)).Round(6)
			idx += 4
			rawLatitude := int32(binary.BigEndian.Uint32(dataPayload[idx : idx+4]))
			resData.Latitude = decimal.NewFromInt(int64(rawLatitude)).Div(decimal.NewFromInt(1e7)).Round(6)
			idx += 4
			resData.Altitude = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Angle = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Satelites = dataPayload[idx]
			idx += 1
			resData.Speed = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Event_io_id = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			resData.Total_avl_record = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			idx += 2
			iter := binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			resData.Avl_record = make(map[string]interface{})
			resData.Avl_record["n1_avl"] = iter
			idx += 2
			for range iter {
				resData.Avl_record[strconv.Itoa(int(binary.BigEndian.Uint16(dataPayload[idx:idx+2])))] = dataPayload[idx+2]
				idx += 3
			}
			iter = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			resData.Avl_record["n2_avl"] = iter
			idx += 2
			for range iter {
				resData.Avl_record[strconv.Itoa(int(binary.BigEndian.Uint16(dataPayload[idx:idx+2])))] = binary.BigEndian.Uint16(dataPayload[idx+2 : idx+4])
				idx += 4
			}
			iter = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			resData.Avl_record["n4_avl"] = iter
			idx += 2
			for range iter {
				resData.Avl_record[strconv.Itoa(int(binary.BigEndian.Uint16(dataPayload[idx:idx+2])))] = binary.BigEndian.Uint32(dataPayload[idx+2 : idx+6])
				idx += 6
			}
			iter = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			resData.Avl_record["n8_avl"] = iter
			idx += 2
			for range iter {
				resData.Avl_record[strconv.Itoa(int(binary.BigEndian.Uint16(dataPayload[idx:idx+2])))] = binary.BigEndian.Uint64(dataPayload[idx+2 : idx+10])
				idx += 10
			}
			iter = binary.BigEndian.Uint16(dataPayload[idx : idx+2])
			resData.Avl_record["nx_avl"] = iter
			idx += 2
			for range iter {
				nxAvlLength := binary.BigEndian.Uint16(dataPayload[idx+2 : idx+4])
				resData.Avl_record[strconv.Itoa(int(binary.BigEndian.Uint16(dataPayload[idx:idx+2])))] = new(big.Int).SetBytes(dataPayload[idx+4 : idx+4+nxAvlLength])
				idx += 4 + nxAvlLength
			}
			result.Payload = append(result.Payload, resData)
		}

	}

	return result, nil
}
