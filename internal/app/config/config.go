package config

import "time"

type MonitorConfig struct {
	// Interval at which ticker ticks
	TickerDuration time.Duration
}
