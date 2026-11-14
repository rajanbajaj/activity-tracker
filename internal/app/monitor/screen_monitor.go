package monitor

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/activity-tracker/internal/app/activity"
	"github.com/activity-tracker/internal/app/collector"
	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/utils"
)

// monitor type
type ScreenMonitor struct {
	State      MonitorState
	Collectors []collector.Collector
	Config     config.MonitorConfig
	Logs       map[string]activity.Activity
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Start(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	if sMonitor.State != StateStopped {
		return
	}

	ticker := time.NewTicker(sMonitor.Config.TickerDuration)
	defer ticker.Stop()
	sMonitor.State = StateRunning

	for {
		select {
		case <-ctx.Done():
			sMonitor.Stop()

			fmt.Println("#########################")
			utils.PrintLogs(sMonitor.Logs)
			fmt.Println("#########################")

			// stop monitor
			fmt.Printf("Monitor state: %s", sMonitor.State.String())
			return
		case <-ticker.C:
			utils.PumpEvents()

			if ctx.Err() != nil {
				return
			}

			if sMonitor.State != StateRunning {
				continue
			} // honors Pause

			sMonitor.Collect(ctx)
		}
	}
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Pause() {
	if sMonitor.State != StateRunning {
		return
	}

	sMonitor.State = StatePaused
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Resume() {
	if sMonitor.State != StatePaused {
		return
	}

	sMonitor.State = StateRunning
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Stop() {
	if sMonitor.State != StateRunning && sMonitor.State != StatePaused {
		return
	}

	sMonitor.State = StateStopped
}

func (sMonitor *ScreenMonitor) GetConfig() config.MonitorConfig {
	return sMonitor.Config
}

func (sMonitor *ScreenMonitor) GetLogs() map[string]activity.Activity {
	return sMonitor.Logs
}

func (sMonitor *ScreenMonitor) Collect(ctx context.Context) {
	for _, c := range sMonitor.Collectors {
		if err := c.Collect(ctx); err != nil {
			log.Printf("collection failed: %v", err)
		}
	}
}
