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

// Factory method for monitor creation
func CreateNewScreenMonitor() monitor.Monitor {

	// create monitor config
	config := config.MonitorConfig{
		SaveLogsToFile:     true,
		TickerDuration:     2 * time.Second,
		MinimumLogDuration: 10 * time.Minute,
	}

	// create collectors collection
	logs := make(map[string]activity.Activity)
	collection := []collector.ICollector{
		&collector.AppActivityCollector{Logs: logs, Config: config},
		// &ScreenshotCollector{},
	}

	// create and return monitor
	var monitor *monitor.Monitor = &monitor.Monitor{
		State:      monitor.StateStopped,
		Collectors: collection,
		Config:     config,
		Logs:       logs,
	}
	return *monitor
}

func main() {
	// create a context that send stop signal on keyboard interrupt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// create waitgroup semaphore
	var wg sync.WaitGroup
	wg.Add(1)

	// create a monitor and start
	fmt.Println("Program running. Press Ctrl+C to stop...")
	var m monitor.Monitor = CreateNewScreenMonitor()
	m.Start(ctx, &wg)
	wg.Wait()
	fmt.Println("Exited cleanly.")
}
