package config

import "time"

type MonitorConfig struct {
	SaveLogsToFile bool
	TickerDuration time.Duration
}
