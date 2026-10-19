package service

import (
	"device_hub_service/registry"
	"device_hub_service/util/logger"
	"log/slog"
	"time"
)

// starterPollInterval is how often the poller re-checks registered vehicles
// for a pending starter-control or geofence command. Temporary stand-in for the
// RabbitMQ live-trigger path (see StartStarterConsumer) until the BE side
// publishing those events is ready.
const starterPollInterval = 5 * time.Second

var logStarterPoller *slog.Logger = logger.GetLogger("service starter poller")

// StartStarterPoller launches a long-running ticker that, every
// starterPollInterval, checks each vehicle currently registered (i.e. with a
// live connection) on this instance for a pending starter-control or geofence command
// and triggers immediate delivery if one exists. Scoped to registered
// vehicles only, so it never scans the full vehicle table.
func StartStarterPoller() {
	go func() {
		ticker := time.NewTicker(starterPollInterval)
		defer ticker.Stop()
		for range ticker.C {
			pollRegisteredVehicles()
		}
	}()
}

func pollRegisteredVehicles() {
	for _, vehicleID := range registry.RegisteredVehicles() {
		if HasPendingStarterControl(vehicleID) || HasPendingGeofenceControl(vehicleID) {
			registry.Trigger(vehicleID)
		}
	}
}
