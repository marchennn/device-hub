package service

import (
	"device_hub_service/model"
	"testing"
)

func TestDetermineExcavatorStatus(t *testing.T) {
	tests := []struct {
		name     string
		ignition bool
		din1     bool
		expected model.VehicleStatus
	}{
		{
			name:     "ignition off is stopped",
			ignition: false,
			din1:     false,
			expected: "STOPPED",
		},
		{
			name:     "ignition on and DIN1 off is idle",
			ignition: true,
			din1:     false,
			expected: "IDLE",
		},
		{
			name:     "ignition on and DIN1 on is operating",
			ignition: true,
			din1:     true,
			expected: "OPERATING",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := determineVehicleStatus(
				"EXCAVATOR",
				test.ignition,
				test.din1,
				0,
				5,
			)

			if got != test.expected {
				t.Errorf(
					"expected %s, got %s",
					test.expected,
					got,
				)
			}
		})
	}
}
