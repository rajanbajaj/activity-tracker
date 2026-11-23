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
	"github.com/activity-tracker/internal/app/storage"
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
		StoreType:      storage.StoreType(storage.Sqlite),
	}
	m := monitor.NewScreenMonitor(config)

	/********************************************
	* this can't be run using go routines becasue
	* the event pumps works on main thread
	* go routine will push it to a fork so the thread
	* will not recieve. So That is pushed one layer deep.
	***********************************************/
	// start monitor
	m.Start(ctx, &wg)

	wg.Wait()
	fmt.Println("Exited cleanly.")
}
