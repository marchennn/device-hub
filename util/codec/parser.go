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

// AVL IDs backing ParseOBDData, sourced from two different tables in
// Teltonika's FMC150 parameter list
// (https://wiki.teltonika-gps.com/view/FMC150_Teltonika_Data_Sending_Parameters_ID):
//   - "OBD elements": true OBD-II PIDs, only present when the vehicle has a
//     paired OBD dongle (FM3001/FMT100/MTB100).
//   - "CAN adapters elements": read directly off the vehicle's CAN bus via a
//     CAN cable, independent of any OBD dongle.
//
// EngineRPM, FuelLevelPercent, EngineCoolantTemperature and OBDModuleVoltage
// are sourced from CAN adapters (AVL 85, 89, 115, 168) instead of OBD, since
// FMC150's CAN table doesn't expose a Number of DTC / Fault Codes
// equivalent, so those two stay on OBD. Note EngineCoolantTemperature is
// actually CAN's "Engine Temperature" (CAN has no separate coolant-only
// reading) and OBDModuleVoltage is CAN's "Battery Voltage" (CAN has no
// control-module-voltage reading) — both are the closest available
// substitutes, not exact matches. EngineLoad, FuelPressure,
// IntakeAirTemperature, OilTemperature and EngineFuelRate have no CAN
// adapters equivalent at all on FMC150, so they stay sourced from OBD.
//
// TODO: the remaining trackerv2_dev.vehicle_obd_raw columns — dtc,
// oil_pressure, engine_hour_total, vehicle_odometer_reading, fuel_used_today,
// average_fuel_consumption, calculated_instant_fuel_consumption,
// commanded_boost_pressure_a/b, boost_pressure_sensor_a/b,
// transmission_actual_gear, relative_accelerator_pedal_position,
// exhaust_pressure_sensor_bank_1/2, exhaust_gas_temperature_bank_*_sensor_*,
// def_tank_temperature, def_tank_level, dpf_gpf_soot,
// dpf_regenerative_in_progress, nox_sensor_concentration_bank_1_sensor_* —
// still have unconfirmed/unwired AVL IDs, so ParseOBDData leaves those
// fields at zero value until they're supplied.
const (
	avlOBDNumberOfDTCs           = "30"  // OBD elements
	avlOBDEngineLoad             = "31"  // OBD elements — no CAN adapters equivalent
	avlCANEngineTemp             = "115" // CAN adapters — substitute for coolant temperature
	avlOBDFuelPressure           = "34"  // OBD elements — no CAN adapters equivalent
	avlCANEngineRPM              = "85"  // CAN adapters
	avlOBDIntakeAirTemp          = "39"  // OBD elements — no CAN adapters equivalent
	avlCANFuelLevel              = "89"  // CAN adapters
	avlCANBatteryVoltage         = "168" // CAN adapters — substitute for control module voltage
	avlOBDEngineOilTemp          = "58"  // OBD elements — no CAN adapters equivalent
	avlOBDEngineFuelRate         = "60"  // OBD elements — no CAN adapters equivalent
	avlCANFuelConsumed           = "83"  // CAN adapters — resets on device/ECU restart
	avlCANFuelConsumedCounted    = "107" // CAN adapters — persistent lifetime counter
	avlCANEngineHourTotal        = "102" // CAN adapters — resets on device/ECU restart, minutes
	avlCANEngineHourTotalCounted = "103" // CAN adapters — persistent lifetime counter, minutes
)

// ParseOBDData extracts the known OBD (II) and CAN adapters AVL elements out
// of a decoded Codec8/8E AVL record into model.VehicleOBDLogsRawPayload.
// hasOBD reflects whether the vehicle has an OBD/CAN-reading device attached
// at all (feature_id=3 in vehicle_features) — when it's false, ParseOBDData
// returns nil immediately without looking at any of these AVL IDs, whether
// they're OBD (II) or CAN adapters sourced, since on an uninstrumented
// vehicle the same numeric AVL IDs could be sent by other equipment for an
// unrelated purpose. It also returns nil when hasOBD is true but the record
// happens to carry none of the known AVL IDs, so callers can skip
// storing/broadcasting OBD data for packets that don't include any.
func ParseOBDData(avlRecord map[string]interface{}, hasOBD bool) *model.VehicleOBDLogsRawPayload {
	if !hasOBD {
		return nil
	}

	obd := new(model.VehicleOBDLogsRawPayload)
	found := false

	if val, ok := avlRecord[avlOBDEngineLoad].(uint8); ok {
		obd.CalculatedEngineLoadValue = decimal.NewFromInt(int64(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDFuelPressure].(uint16); ok {
		obd.FuelPressure = decimal.NewFromInt(int64(val))
		found = true
	}
	if val, ok := avlRecord[avlOBDIntakeAirTemp].(uint8); ok {
		obd.IntakeAirTemperature = int16(int8(val))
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
	// Engine Temperature (CAN adapters, AVL 115): signed, x0.1 degC. Rounded
	// to whole degrees to match EngineCoolantTemperature's int16 shape.
	if val, ok := avlRecord[avlCANEngineTemp].(uint16); ok {
		obd.EngineCoolantTemperature = int16(decimal.NewFromInt(int64(int16(val))).Div(decimal.NewFromInt(10)).Round(0).IntPart())
		found = true
	}
	if val, ok := avlRecord[avlCANEngineRPM].(uint16); ok {
		obd.EngineRPM = val
		found = true
	}
	if val, ok := avlRecord[avlCANFuelLevel].(uint8); ok {
		obd.FuelLevelPercent = decimal.NewFromInt(int64(val))
		found = true
	}
	// Battery Voltage (CAN adapters, AVL 168) carries no documented
	// multiplier (raw value is already volts), unlike the OBD element it
	// replaces which was x0.001.
	if val, ok := avlRecord[avlCANBatteryVoltage].(uint16); ok {
		obd.OBDModuleVoltage = decimal.NewFromInt(int64(val))
		found = true
	}
	if val, ok := avlRecord[avlCANFuelConsumed].(uint32); ok {
		obd.FuelConsumed = decimal.NewFromInt(int64(val)).Div(decimal.NewFromInt(10))
		found = true
	}
	if val, ok := avlRecord[avlCANFuelConsumedCounted].(uint32); ok {
		obd.FuelConsumedCounted = decimal.NewFromInt(int64(val)).Div(decimal.NewFromInt(10))
		found = true
	}
	// Raw AVL 102/103 are in minutes; vehicle_obd_raw.engine_hour_total(_counted)
	// store seconds, so convert here rather than downstream.
	if val, ok := avlRecord[avlCANEngineHourTotal].(uint32); ok {
		obd.EngineHourTotal = decimal.NewFromInt(int64(val) * 60)
		found = true
	}
	if val, ok := avlRecord[avlCANEngineHourTotalCounted].(uint32); ok {
		obd.EngineHourTotalCounted = decimal.NewFromInt(int64(val) * 60)
		found = true
	}

	if !found {
		return nil
	}
	return obd
}

// EngineHourTotalCountedSeconds returns the CAN adapters persistent engine
// worktime counter (AVL 103, "Engine Worktime (counted)") converted to
// seconds, and whether it was present in this AVL record. Unlike AVL 102
// ("Engine Total Hours"), this counter survives device/ECU restarts, which
// makes it a trustworthy override source for the vehicle's own accumulated
// hour meter — but, like ParseOBDData, only for vehicles with an OBD/CAN
// device attached (feature_id=3); callers must check that themselves before
// calling this, since it does no such gating on its own.
func EngineHourTotalCountedSeconds(avlRecord map[string]interface{}) (uint32, bool) {
	val, ok := avlRecord[avlCANEngineHourTotalCounted].(uint32)
	if !ok {
		return 0, false
	}
	return val * 60, true
}

// CANFuelLevelPercent returns the CAN adapters fuel level (AVL 89, 0-100%),
// read straight from the vehicle, and whether it was present in this AVL
// record. As with EngineHourTotalCountedSeconds, callers must check the
// vehicle has an OBD/CAN device attached (feature_id=3) before calling this.
func CANFuelLevelPercent(avlRecord map[string]interface{}) (uint8, bool) {
	val, ok := avlRecord[avlCANFuelLevel].(uint8)
	return val, ok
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
