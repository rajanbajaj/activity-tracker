package config

import "time"

type MonitorConfig struct {
	SaveLogsToFile bool

	// Interval at which ticker ticks
	TickerDuration time.Duration

	// minimum duration an app should be active to create activity slot
	MinimumLogDuration time.Duration
}
