package model

import "time"

type ControlStarter string

type VehicleStareterInfo struct {
	ControlStarter ControlStarter
	Model          string
	Brand          string
	CreatedAt      time.Time
}

type VehicleStareterUpdate struct {
	VehicleID      uint32
	CreatedAt      time.Time
	ControlStarter ControlStarter
	UpdatedAt      time.Time
}
