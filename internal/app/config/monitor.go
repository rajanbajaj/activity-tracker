package config

import (
	"time"

	"github.com/activity-tracker/internal/app/storage"
)

type MonitorConfig struct {
	// Interval at which ticker ticks
	TickerDuration time.Duration
	StoreType      storage.StoreType
}

func DefaultMonitorConfig() MonitorConfig {
	return MonitorConfig{
		TickerDuration: 200 * time.Millisecond,
		StoreType:      storage.StoreType(storage.Sqlite),
	}
}
