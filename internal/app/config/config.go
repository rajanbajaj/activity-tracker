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
