package activity

import (
	"time"
	"uuid"
)

// log item
type Activity struct {
	Id       uuid.UUID
	Bundle   string
	Name     string
	Title    string
	Start    time.Time
	End      time.Time
	Duration time.Duration
}
