package domain

import "time"

type Node struct {
	UserID    string
	DeviceID  string
	PublicKey string
	UpdatedAt time.Time
}
