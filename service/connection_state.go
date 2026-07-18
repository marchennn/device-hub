package service

import (
	"context"
	"device_hub_service/redist"
	"fmt"
	"time"
)

// connectionStateTTL covers the 60s idle read-deadline plus a buffer, so a
// crashed process (which skips CodecConn's defer cleanup) self-heals.
const connectionStateTTL = 90 * time.Second

func getConnectionStateKey(vehicleID uint32) string {
	return fmt.Sprintf("vehicle:connected:%d", vehicleID)
}

// SetConnectionState marks (or refreshes) vehicleID as having a live, ACKed
// TCP connection. Call on every successful ACK write, not just once, so the
// TTL keeps getting refreshed.
func SetConnectionState(vehicleID uint32) error {
	key := getConnectionStateKey(vehicleID)
	return redist.GetRedis().Client.Set(context.Background(), key, "1", connectionStateTTL).Err()
}

func ClearConnectionState(vehicleID uint32) error {
	key := getConnectionStateKey(vehicleID)
	return redist.GetRedis().Client.Del(context.Background(), key).Err()
}

// IsConnected is for external observability (API/dashboard) only; it is not
// used for routing starter-control commands, which goes through registry.
func IsConnected(vehicleID uint32) bool {
	key := getConnectionStateKey(vehicleID)
	n, err := redist.GetRedis().Client.Exists(context.Background(), key).Result()
	return err == nil && n > 0
}
