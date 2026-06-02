package codec

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	CODEC8    uint8 = 0x08
	CODEC8EXT uint8 = 0x8E
	CODECID   uint8 = 0x0C
	CODECTYPE uint8 = 0x06
)

type CodecData struct {
	CodecType       uint8
	CodecID         uint8
	TotalPacketData uint8
	ResponseType    byte
	Payload         []CodecPayload
}

type CodecPayload struct {
	Timestamp        time.Time
	Priority         uint8
	Longitude        decimal.Decimal
	Latitude         decimal.Decimal
	Altitude         uint16
	Angle            uint16
	Satelites        uint8
	Speed            uint16
	Event_io_id      uint16
	Total_avl_record uint16
	Avl_record       map[string]interface{}
	Odometer         int64
	HourMeter		 uint32
}