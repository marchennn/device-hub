package service

import (
	"device_hub_service/util/codec"
)

func processVehicleOdometer(dt *codec.CodecPayload) {
    if raw, ok := dt.Avl_record["16"].(uint32); ok {
        val := int64(raw)

        if val%1000 == 0 {
            dt.Odometer = val / 1000
        } else {
            dt.Odometer = (val / 1000) + 1
        }
        return
    }

    dt.Odometer = 0
}
