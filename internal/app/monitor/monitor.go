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
	Logs       map[string]*activity.Activity

	mu     sync.Mutex
	dataMu sync.Mutex
	cancel context.CancelFunc
}

// Factory method for monitor creation
func NewScreenMonitor(config config.MonitorConfig) *Monitor {
	// create collectors collection
	logs := make(collector.Logs)
	appActivityCollector := collector.NewAppActivityCollector(logs, config)
	collection := []collector.ICollector{
		appActivityCollector,
		// &ScreenshotCollector{},
	}

	// create and return Monitor
	return &Monitor{
		State:      StateStopped,
		Collectors: collection,
		Config:     config,
		Logs:       logs,
	}
}

// concrete methods for screen Monitor
func (m *Monitor) Start(ctx context.Context, wg *sync.WaitGroup) {
	m.run(ctx, wg, utils.PumpEvents)
}

func (m *Monitor) run(ctx context.Context, wg *sync.WaitGroup, pump func()) {
	m.mu.Lock()
	if m.State != StateStopped {
		m.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.State = StateRunning
	m.mu.Unlock()
	ticker := time.NewTicker(m.Config.TickerDuration)
	defer ticker.Stop()
	// Keep pumping desktop events on the main thread while a single worker samples.
	ticks := make(chan struct{})
	done := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(done)
		for range ticks {
			if ctx.Err() == nil {
				m.collect(ctx)
			}
		}
		m.dataMu.Lock()
		defer m.dataMu.Unlock()
		for _, c := range m.Collectors {
			if f, ok := c.(interface{ Flush() error }); ok {
				if err := f.Flush(); err != nil {
					log.Printf("final activity save failed: %v", err)
				}
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			close(ticks)
			<-done
			cancel()
			m.mu.Lock()
			m.State = StateStopped
			m.cancel = nil
			m.mu.Unlock()
			return
		case <-ticker.C:
			pump()
			m.mu.Lock()
			if m.State == StateRunning {
				// Drop ticks while the previous sample is still running.
				select {
				case ticks <- struct{}{}:
				default:
				}
			}
			m.mu.Unlock()
		}
	}
}

func (m *Monitor) Pause() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.State != StateRunning {
		return
	}

	m.State = StatePaused
	fmt.Println("Monitor Paused...")
}

// concrete methods for screen monitor
func (m *Monitor) Resume() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.State != StatePaused {
		return
	}

	m.State = StateRunning
	fmt.Println("Monitor Resumed...")
}

// concrete methods for screen monitor
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.State != StateRunning && m.State != StatePaused {
		return
	}

	if m.cancel != nil {
		m.cancel()
	}
}

func (m *Monitor) GetConfig() config.MonitorConfig {
	return m.Config
}

func (m *Monitor) GetLogs() map[string]*activity.Activity {
	m.dataMu.Lock()
	defer m.dataMu.Unlock()
	snapshot := make(map[string]*activity.Activity, len(m.Logs))
	for k, v := range m.Logs {
		copy := *v
		snapshot[k] = &copy
	}
	return snapshot
}

func (m *Monitor) collect(ctx context.Context) {
	m.dataMu.Lock()
	defer m.dataMu.Unlock()

	for _, c := range m.Collectors {
		if err := c.Collect(ctx); err != nil {
			log.Printf("collection failed: %v", err)
		}
	}
}
