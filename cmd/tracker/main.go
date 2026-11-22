package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"time"

	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/monitor"
)

func init() {
	runtime.LockOSThread()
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
	config := config.MonitorConfig{
		TickerDuration: 200 * time.Millisecond,
	}
	m := monitor.NewScreenMonitor(config)

	// start monitor
	m.Start(ctx, &wg)

	wg.Wait()
	fmt.Println("Exited cleanly.")
}
