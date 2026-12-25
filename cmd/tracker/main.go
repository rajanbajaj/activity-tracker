package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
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

func startHttpServer(ctx context.Context, m *monitor.Monitor) error {
	fmt.Println("Starting http server...")

	// API routes
	http.HandleFunc("POST /api/v1/tracker", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Action string `json:"action"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		switch req.Action {
		case "pause":
			m.Pause()
			w.Write([]byte("Action accepted: " + req.Action))
		case "resume":
			m.Resume()
			w.Write([]byte("Action accepted: " + req.Action))
		default:
			http.Error(w, "invalid action", http.StatusBadRequest)
		}
	})

	// Leaving Handler nil tells http.Server to use http.DefaultServeMux
	srv := &http.Server{Addr: ":8080"}

	go func() {
		<-ctx.Done()
		srv.Shutdown(context.Background())
	}()

	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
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
	// create a context that send stop signal on keyboard interrupt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// create waitgroup semaphore
	var wg sync.WaitGroup

	// start http server in background with given context
	go startHttpServer(ctx, m)

	// start monitor
	m.Start(ctx, &wg)

	wg.Wait()
	fmt.Println("Exited cleanly.")
}
