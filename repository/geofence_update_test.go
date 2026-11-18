package repository

import "testing"

func TestRequireOneGeofenceRow(t *testing.T) {
	cases := []struct {
		name     string
		affected int64
		wantErr  bool
	}{
		{"one row updated", 1, false},
		{"missing control task", 0, true},
		{"unexpected multiple updates", 2, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := requireOneGeofenceRow(42, tc.affected)
			if (err != nil) != tc.wantErr {
				t.Fatalf("affected=%d, err=%v", tc.affected, err)
			}
		})
	}
}
