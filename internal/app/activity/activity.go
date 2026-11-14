package activity

import "time"

// log item
type Activity struct {
	Bundle   string
	Name     string
	Title    string
	Start    time.Time
	End      time.Time
	Duration time.Duration
}
