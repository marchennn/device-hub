package registry

import "sync"

var conns sync.Map // map[uint32]chan struct{}

// Register associates vehicleID with the trigger channel owned by its
// CodecConn goroutine so an external event (RabbitMQ) can wake it up.
func Register(vehicleID uint32, trigger chan struct{}) {
	conns.Store(vehicleID, trigger)
}

// Deregister removes the mapping only if it still points at this exact
// channel, so a stale goroutine's cleanup can never clobber a newer
// connection's registration during a reconnect race.
func Deregister(vehicleID uint32, trigger chan struct{}) {
	conns.CompareAndDelete(vehicleID, trigger)
}

// Trigger signals the vehicle's connection goroutine, if this instance
// holds one, to check for and deliver a pending starter-control command.
// Returns false if the vehicle has no live connection on this instance.
func Trigger(vehicleID uint32) bool {
	v, ok := conns.Load(vehicleID)
	if !ok {
		return false
	}
	ch := v.(chan struct{})
	select {
	case ch <- struct{}{}:
	default: // a trigger is already pending delivery; drop duplicate
	}
	return true
}

// RegisteredVehicles returns the vehicle IDs with a live connection on this
// instance right now. Used by the DB poller to scope its checks to vehicles
// that are actually online here, instead of scanning every vehicle in the DB.
func RegisteredVehicles() []uint32 {
	var ids []uint32
	conns.Range(func(key, _ any) bool {
		ids = append(ids, key.(uint32))
		return true
	})
	return ids
}
