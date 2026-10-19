package model

type GeofenceShape string

const (
	GeofenceShapeCircle    GeofenceShape = "CIRCLE"
	GeofenceShapeRectangle GeofenceShape = "RECTANGLE"
)

// GeofenceTask is one PENDING vehicle_control_statuses row (type GEOFENCE)
// joined with the geofence it points at and the vehicle's device model.
// Coordinates are float64 (cast in SQL): 6 decimal places fit comfortably.
// Fields belonging to the other shape are nil.
type GeofenceTask struct {
	ControlID  int64
	VehicleID  uint32
	GeofenceID int32
	Name       string
	Shape      GeofenceShape
	Slot       *int32

	CenterLatitude  *float64
	CenterLongitude *float64
	RadiusMeter     *int32

	Latitude1  *float64
	Longitude1 *float64
	Latitude2  *float64
	Longitude2 *float64

	Brand string
	Model string
}

type GeofenceEventType string

const (
	GeofenceEventEnter GeofenceEventType = "ENTER"
	GeofenceEventExit  GeofenceEventType = "EXIT"
)

// GeofenceEvent is the payload published to the vehicle.geofence exchange.
// GeofenceID is nil when the device reported a slot that is not in the DB.
// Latitude/Longitude are fixed 6-decimal strings so BE parses them as decimal.
type GeofenceEvent struct {
	VehicleID  uint32            `json:"vehicle_id"`
	GeofenceID *int32            `json:"geofence_id"`
	Slot       int32             `json:"slot"`
	Event      GeofenceEventType `json:"event"`
	Timestamp  string            `json:"timestamp"`
	Latitude   string            `json:"latitude"`
	Longitude  string            `json:"longitude"`
}
