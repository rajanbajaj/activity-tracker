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
type Monitor struct {
	State      MonitorState
	Collectors []collector.ICollector
	Config     config.MonitorConfig
	Logs       map[string]activity.Activity

	cancel context.CancelFunc
}

// concrete methods for screen monitor
func (m *Monitor) Start(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	ctx, cancel := context.WithCancel(ctx)
	m.cancel = cancel

	if m.State != StateStopped {
		return
	}

	ticker := time.NewTicker(m.Config.TickerDuration)
	defer ticker.Stop()
	m.State = StateRunning

	for {
		select {
		case <-ctx.Done():
			m.Stop()

			fmt.Println("#########################")
			utils.PrintLogs(m.Logs)
			fmt.Println("#########################")

			// stop monitor
			fmt.Printf("Monitor state: %s", m.State.String())
			return
		case <-ticker.C:
			utils.PumpEvents()

			if ctx.Err() != nil {
				return
			}

			if m.State != StateRunning {
				continue
			} // honors Pause

			m.Collect(ctx)
		}
	}
}

// concrete methods for screen monitor
func (m *Monitor) Pause() {
	if m.State != StateRunning {
		return
	}

	m.State = StatePaused
}

// concrete methods for screen monitor
func (m *Monitor) Resume() {
	if m.State != StatePaused {
		return
	}

	m.State = StateRunning
}

// concrete methods for screen monitor
func (m *Monitor) Stop() {
	if m.State != StateRunning && m.State != StatePaused {
		return
	}

	if m.cancel != nil {
		m.cancel()
	}

	m.State = StateStopped
}

func (m *Monitor) GetConfig() config.MonitorConfig {
	return m.Config
}

func (m *Monitor) GetLogs() map[string]activity.Activity {
	return m.Logs
}

func (m *Monitor) Collect(ctx context.Context) {
	for _, c := range m.Collectors {
		if err := c.Collect(ctx); err != nil {
			log.Printf("collection failed: %v", err)
		}
	}
}
