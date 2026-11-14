package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"time"

	"github.com/activity-tracker/internal/app/activity"
	"github.com/activity-tracker/internal/app/collector"
	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/monitor"
)

func init() {
	runtime.LockOSThread()
}

// // monitor interface
// type Monitor interface {
// 	Start(ctx context.Context, wg *sync.WaitGroup)
// 	Pause()
// 	Resume()
// 	Stop()
// 	GetConfig() MonitorConfig
// 	GetLogs() map[string]Activity
// 	Collect(ctx context.Context)
// }

// type MonitorConfig struct {
// 	SaveLogsToFile bool
// 	TickerDuration time.Duration
// }

func CreateNewScreenMonitor() monitor.Monitor {
	config := config.MonitorConfig{
		SaveLogsToFile: true,
		TickerDuration: 2 * time.Second,
	}

	logs := make(map[string]activity.Activity)
	collection := []collector.Collector{
		&collector.AppActivityCollector{Logs: logs, Config: config},
		// &ScreenshotCollector{},
	}
	var monitor monitor.Monitor = &monitor.ScreenMonitor{
		State:      monitor.StateStopped,
		Collectors: collection,
		Config:     config,
		Logs:       logs,
	}
	return monitor
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var wg sync.WaitGroup
	wg.Add(1)

	var m monitor.Monitor = CreateNewScreenMonitor()
	fmt.Println("Program running. Press Ctrl+C to stop...")
	m.Start(ctx, &wg)
	wg.Wait()
	fmt.Println("Exited cleanly.")
}
