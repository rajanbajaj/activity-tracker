package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"sync"

	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/monitor"
	"github.com/activity-tracker/internal/app/server"
	"github.com/activity-tracker/internal/app/storage"
)

func init() {
	runtime.LockOSThread()
}

func main() {
	summary := flag.Bool("summary", false, "print saved SQLite activity totals by app, longest first")
	flag.Parse()
	if *summary {
		store, err := storage.NewSqliteConn("activities.db")
		if err != nil {
			log.Fatal(err)
		}
		defer store.DB.Close()
		totals, err := store.AppTotals(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		for _, a := range totals {
			fmt.Printf("%s\t%s\t%s\n", a.Duration, a.Name, a.Bundle)
		}
		return
	}
	fmt.Println("Program running. Press Ctrl+C to stop...")
	monitorConfig := config.DefaultMonitorConfig()
	m := monitor.NewScreenMonitor(monitorConfig)

	/********************************************
	* this can't be run using go routines becasue
	* the event pumps works on main thread
	* go routine will push it to a fork so the thread
	* will not recieve. So That is pushed one layer deep.
	***********************************************/
	// create a context that send stop signal on keyboard interrupt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// create waitgroup semaphore
	var wg sync.WaitGroup

	// start http server in background with given context
	serverConfig := config.DefaultServerConfig()
	server.StartNewHttpServer(serverConfig, ctx, m)

	// start monitor
	m.Start(ctx, &wg)

	wg.Wait()
	fmt.Println("Exited cleanly.")
}
