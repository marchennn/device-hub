package codec

import (
	"device_hub_service/model"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ErrGeofenceParamsUnknown means the slot's setparam ID block is not known
// yet. Callers must treat it as "not ready", not as a delivery failure, so
// PENDING tasks are not burned.
var ErrGeofenceParamsUnknown = errors.New("geofence setparam IDs not confirmed yet")

// FMB920 Manual Geofence parameters, as offsets from the zone's base ID
// (zone 1: 20100..20111, Teltonika wiki "Manual Geofence").
const (
	geozoneOffsetPriority = 0 // 0 disabled, 1 low, 2 high, 3 panic
	geozoneOffsetOperand  = 1 // 0 none, 1 exit, 2 enter, 3 both
	geozoneOffsetEventual = 2 // eventual records: 0 disable, 1 enable
	geozoneOffsetShape    = 4 // 0 circle, 1 rectangle
	geozoneOffsetRadius   = 5 // metres
	geozoneOffsetX1       = 6 // longitude
	geozoneOffsetY1       = 7 // latitude
	geozoneOffsetX2       = 8 // longitude
	geozoneOffsetY2       = 9 // latitude

	geozonePriorityHigh = 2
	geozoneOperandBoth  = 3
	geozoneShapeCircle  = 0
	geozoneShapeRect    = 1
)

// geozoneBaseID maps a slot to the first parameter ID of its block.
// TODO: only zone 1 is confirmed; add the other zones' base IDs from the
// FMB920 parameter list.
var geozoneBaseID = map[int32]int{
	1: 20100,
}

// GeofenceSetParam builds the Codec12 `setparam` command that writes one
// geofence into its device slot, enabled with ENTER and EXIT events.
func GeofenceSetParam(t *model.GeofenceTask) ([]byte, error) {
	if t.Slot == nil {
		return nil, errors.New("geofence has no slot")
	}
	base, ok := geozoneBaseID[*t.Slot]
	if !ok {
		return nil, fmt.Errorf("slot %d: %w", *t.Slot, ErrGeofenceParamsUnknown)
	}

	var params []string
	set := func(offset int, value string) {
		params = append(params, fmt.Sprintf("%d:%s", base+offset, value))
	}

	set(geozoneOffsetPriority, strconv.Itoa(geozonePriorityHigh))
	set(geozoneOffsetOperand, strconv.Itoa(geozoneOperandBoth))
	set(geozoneOffsetEventual, "1")

	switch t.Shape {
	case model.GeofenceShapeCircle:
		if t.CenterLatitude == nil || t.CenterLongitude == nil || t.RadiusMeter == nil {
			return nil, errors.New("circle geofence is missing center or radius")
		}
		set(geozoneOffsetShape, strconv.Itoa(geozoneShapeCircle))
		set(geozoneOffsetRadius, strconv.Itoa(int(*t.RadiusMeter)))
		set(geozoneOffsetX1, formatCoord(*t.CenterLongitude))
		set(geozoneOffsetY1, formatCoord(*t.CenterLatitude))
	case model.GeofenceShapeRectangle:
		if t.Latitude1 == nil || t.Longitude1 == nil || t.Latitude2 == nil || t.Longitude2 == nil {
			return nil, errors.New("rectangle geofence is missing corners")
		}
		// BE sends two opposite corners in any order; normalise to
		// lower-left (X1,Y1) and upper-right (X2,Y2).
		set(geozoneOffsetShape, strconv.Itoa(geozoneShapeRect))
		set(geozoneOffsetX1, formatCoord(math.Min(*t.Longitude1, *t.Longitude2)))
		set(geozoneOffsetY1, formatCoord(math.Min(*t.Latitude1, *t.Latitude2)))
		set(geozoneOffsetX2, formatCoord(math.Max(*t.Longitude1, *t.Longitude2)))
		set(geozoneOffsetY2, formatCoord(math.Max(*t.Latitude1, *t.Latitude2)))
	default:
		return nil, fmt.Errorf("unknown geofence shape %q", t.Shape)
	}

	return buildCodec12Command([]byte("setparam " + strings.Join(params, ";"))), nil
}

func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', 6, 64)
}

// geofenceEventAVL maps the AVL ID of a geozone event to its device slot
// (Teltonika "Eventual I/O elements": Geofence zone 01..07).
// TODO: add zones 08 and up.
var geofenceEventAVL = map[uint16]int32{
	155: 1,
	156: 2,
	157: 3,
	158: 4,
	159: 5,
	61:  6,
	62:  7,
}

// ParseGeofenceEvent reports whether the record was triggered by a geozone
// crossing. Value 0 = left zone, 1 = entered zone; 2/3 are overspeeding
// inside the zone and are ignored.
func ParseGeofenceEvent(p *CodecPayload) (slot int32, event model.GeofenceEventType, ok bool) {
	slot, isZone := geofenceEventAVL[p.Event_io_id]
	if !isZone {
		return 0, "", false
	}
	switch v := p.Avl_record[strconv.Itoa(int(p.Event_io_id))].(type) {
	case uint8:
		if v == 1 {
			return slot, model.GeofenceEventEnter, true
		}
		if v == 0 {
			return slot, model.GeofenceEventExit, true
		}
	}
	return 0, "", false
}
