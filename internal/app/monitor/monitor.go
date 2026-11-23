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
type monitor struct {
	State      MonitorState
	Collectors []collector.ICollector
	Config     config.MonitorConfig
	Logs       map[string]*activity.Activity

	cancel context.CancelFunc
}

// Factory method for monitor creation
func NewScreenMonitor(config config.MonitorConfig) *monitor {

	// create collectors collection
	logs := make(collector.Logs)
	appActivityCollector := collector.NewAppActivityCollector(logs, config)
	collection := []collector.ICollector{
		appActivityCollector,
		// &ScreenshotCollector{},
	}

	// create and return monitor
	return &monitor{
		State:      StateStopped,
		Collectors: collection,
		Config:     config,
		Logs:       logs,
	}
}

// concrete methods for screen monitor
func (m *monitor) Start(ctx context.Context, wg *sync.WaitGroup) {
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

			// stop monitor
			fmt.Printf("monitor state: %s\n", m.State.String())
			return
		case <-ticker.C:
			utils.PumpEvents()

			if ctx.Err() != nil {
				return
			}

			if m.State != StateRunning {
				continue
			} // honors Pause

			wg.Add(1)
			go m.Collect(ctx, wg)
		}
	}
}

// concrete methods for screen monitor
func (m *monitor) Pause() {
	if m.State != StateRunning {
		return
	}

	m.State = StatePaused
}

// concrete methods for screen monitor
func (m *monitor) Resume() {
	if m.State != StatePaused {
		return
	}

	m.State = StateRunning
}

// concrete methods for screen monitor
func (m *monitor) Stop() {
	if m.State != StateRunning && m.State != StatePaused {
		return
	}

	if m.cancel != nil {
		m.cancel()
	}

	m.State = StateStopped
}

func (m *monitor) GetConfig() config.MonitorConfig {
	return m.Config
}

func (m *monitor) GetLogs() map[string]*activity.Activity {
	return m.Logs
}

func (m *monitor) Collect(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	for _, c := range m.Collectors {
		if err := c.Collect(ctx); err != nil {
			log.Printf("collection failed: %v", err)
		}
	}
}
