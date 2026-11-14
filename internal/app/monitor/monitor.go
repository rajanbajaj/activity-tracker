package monitor

import (
	"context"
	"sync"

	"github.com/activity-tracker/internal/app/activity"
	"github.com/activity-tracker/internal/app/config"
)

// monitor interface
type IMonitor interface {
	Start(ctx context.Context, wg *sync.WaitGroup)
	Pause()
	Resume()
	Stop()
	GetConfig() config.MonitorConfig
	GetLogs() map[string]activity.Activity
	Collect(ctx context.Context)
}
