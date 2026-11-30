package repository

import (
	"errors"
	"strings"
	"testing"
)

func TestPendingGeofenceQueryMismatch(t *testing.T) {
	checks := []struct {
		name       string
		taskCount  int
		pending    bool
		wantError  bool
		wantCalled bool
	}{
		{"no pending tasks", 0, false, false, true},
		{"pending task hidden by joins", 0, true, true, true},
		{"task details found", 1, true, false, false},
	}

	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			check := func(vehicleID uint32) (bool, error) {
				called = true
				return tc.pending, nil
			}

			err := validatePendingTaskResult(4, tc.taskCount, check)

			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v, wantError=%v", err, tc.wantError)
			}
			if called != tc.wantCalled {
				t.Fatalf("database check called=%v, want=%v", called, tc.wantCalled)
			}
			if tc.wantError && !strings.Contains(err.Error(), "zero rows") {
				t.Fatalf("unexpected diagnostic error: %v", err)
			}
		})
	}
}

func TestPendingGeofenceQueryError(t *testing.T) {
	dbErr := errors.New("database unavailable")
	check := func(uint32) (bool, error) {
		return false, dbErr
	}

	err := validatePendingTaskResult(4, 0, check)
	if !errors.Is(err, dbErr) {
		t.Fatalf("database error not propagated: %v", err)
	}
}
