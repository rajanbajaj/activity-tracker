package main

import (
	"context"
	"fmt"
	"image/png"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/go-vgo/robotgo"
)

func init() {
	runtime.LockOSThread()
}

/************************************
 * Monitor interface with states
 ************************************/
type MonitorState int

const (
	StateStopped MonitorState = iota
	StateRunning
	StatePaused
)

var stateName = map[MonitorState]string{
	StateStopped: "stop",
	StateRunning: "running",
	StatePaused:  "paused",
}

func (ss MonitorState) String() string {
	return stateName[ss]
}

// monitor interface
type Monitor interface {
	Start(ctx context.Context, wg *sync.WaitGroup)
	Pause()
	Resume()
	Stop()
	GetConfig() MonitorConfig
	GetLogs() map[string]Activity
	Collect(ctx context.Context)
}

type MonitorConfig struct {
	saveLogsToFile bool
	tickerDuration time.Duration
}

/***************************************
 * Using strategy pattern for different
 * collectors for screen monitor
****************************************/
type Collector interface {
	Collect(ctx context.Context) error
}

type ScreenshotCollector struct{}

func (s *ScreenshotCollector) Collect(ctx context.Context) error {
	// capture screenshot
	// Get the title of the currently focused window
	outDir := "./assets/screenshots"
	title := robotgo.GetTitle()
	prefix := strconv.FormatInt(time.Now().Unix(), 10) + "_" + uuid.NewV4().String()
	filename := outDir + "/" + prefix + "_" + strings.ToLower(title) + ".png"

	if data, err := robotgo.CaptureImg(); err != nil {
		return err
	} else {
		f, err := os.Create(filename)
		if err != nil {
			return err
		}
		defer f.Close()

		png.Encode(f, data)
		fmt.Println("capture saved:", filename)
	}
	return nil
}

type AppActivityCollector struct {
	logs   map[string]Activity
	config MonitorConfig
}

func (a *AppActivityCollector) Collect(ctx context.Context) error {
	appName, bundle, _ := robotgo.GetActiveApp()
	title := robotgo.GetTitle()

	// if appName not in map init the record
	_, ok := a.logs[title]
	if !ok {
		a.logs[title] = Activity{
			bundle:   bundle,
			name:     appName,
			title:    title,
			start:    time.Now(),
			end:      time.Now(),
			duration: a.config.tickerDuration,
		}
		return nil
	}

	// update duration and end timestamp
	end := time.Now()
	a.logs[title] = Activity{
		bundle:   a.logs[title].bundle,
		name:     a.logs[title].name,
		title:    a.logs[title].title,
		start:    a.logs[title].start,
		end:      end,
		duration: a.logs[title].duration + a.config.tickerDuration,
	}

	// save logs to file if option selected
	if a.config.saveLogsToFile {
		f, err := os.OpenFile("./out/activity.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			log.Fatal(err)
		}

		currTime := time.Now().Format(time.RFC3339)
		for _, v := range a.logs {
			fmt.Fprintf(f, "%s %s %s %s %s %s %s\n", currTime, v.bundle, v.name, v.title, v.start.Format(time.RFC3339), v.end.Format(time.RFC3339), v.duration)
		}

		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}

	return nil

}

// monitor type
type ScreenMonitor struct {
	state      MonitorState
	collectors []Collector
	config     MonitorConfig
	logs       map[string]Activity
}

// log item
type Activity struct {
	bundle   string
	name     string
	title    string
	start    time.Time
	end      time.Time
	duration time.Duration
}

func printLogs(activeAppDurationMap map[string]Activity) {
	for _, v := range activeAppDurationMap {
		fmt.Printf("%s %s %s %s %s %s\n", v.bundle, v.name, v.title, v.start.Format(time.RFC3339), v.end.Format(time.RFC3339), v.duration)
	}
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Start(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	if sMonitor.state != StateStopped {
		return
	}

	ticker := time.NewTicker(sMonitor.config.tickerDuration)
	defer ticker.Stop()
	sMonitor.state = StateRunning

	for {
		select {
		case <-ctx.Done():
			sMonitor.Stop()

			fmt.Println("#########################")
			printLogs(sMonitor.logs)
			fmt.Println("#########################")

			// stop monitor
			fmt.Printf("Monitor state: %s", sMonitor.state.String())
			return
		case <-ticker.C:
			pumpEvents()

			if ctx.Err() != nil {
				return
			}

			if sMonitor.state != StateRunning {
				continue
			} // honors Pause

			sMonitor.Collect(ctx)
		}
	}
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Pause() {
	if sMonitor.state != StateRunning {
		return
	}

	sMonitor.state = StatePaused
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Resume() {
	if sMonitor.state != StatePaused {
		return
	}

	sMonitor.state = StateRunning
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Stop() {
	if sMonitor.state != StateRunning && sMonitor.state != StatePaused {
		return
	}

	sMonitor.state = StateStopped
}

func (sMonitor *ScreenMonitor) GetConfig() MonitorConfig {
	return sMonitor.config
}

func (sMonitor *ScreenMonitor) GetLogs() map[string]Activity {
	return sMonitor.logs
}

func (sMonitor *ScreenMonitor) Collect(ctx context.Context) {
	for _, collector := range sMonitor.collectors {
		if err := collector.Collect(ctx); err != nil {
			log.Printf("collection failed: %v", err)
		}
	}
}

func CreateNewScreenMonitor() Monitor {
	var config MonitorConfig = MonitorConfig{
		saveLogsToFile: true,
		tickerDuration: 2 * time.Second,
	}

	logs := make(map[string]Activity)
	collection := []Collector{
		&AppActivityCollector{logs: logs, config: config},
		// &ScreenshotCollector{},
	}
	var monitor Monitor = &ScreenMonitor{
		state:      StateStopped,
		collectors: collection,
		config:     config,
		logs:       logs,
	}
	return monitor
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var wg sync.WaitGroup
	wg.Add(1)

	var m Monitor = CreateNewScreenMonitor()
	fmt.Println("Program running. Press Ctrl+C to stop...")
	m.Start(ctx, &wg)
	wg.Wait()
	fmt.Println("Exited cleanly.")
}
