package main

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/go-vgo/robotgo"
)

func init() {
	runtime.LockOSThread()
}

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
	Start(ctx context.Context)
	Pause()
	Resume()
	Stop()
	GetConfig() MonitorConfig
	GetLogs() map[string]Activity
}

type MonitorConfig struct {
	// performance    bool
	screenshot     bool
	appActivity    bool
	log            bool
	tickerDuration time.Duration
}

// monitor type
type ScreenMonitor struct {
	state  MonitorState
	config MonitorConfig
	logs   map[string]Activity
}

// click screenshot
func screenshotAndStore() {
	// Get the title of the currently focused window
	outDir := "./assets/screenshots"
	title := robotgo.GetTitle()
	prefix := strconv.FormatInt(time.Now().Unix(), 10) + "_" + uuid.NewV4().String()
	filename := outDir + "/" + prefix + "_" + strings.ToLower(title) + ".png"

	if data, err := robotgo.CaptureImg(); err != nil {
		fmt.Println("capture failed:", err)
	} else {
		f, err := os.Create(filename)
		if err != nil {
			fmt.Println("capture failed:", err)
		}
		defer f.Close()

		png.Encode(f, data)
		fmt.Println("capture saved:", filename)
	}
}

// log item
type Activity struct {
	name     string
	start    time.Time
	end      time.Time
	duration time.Duration
}

// save logs to a log file
func saveLogsToFile() {
	appName, bundle, pid := robotgo.GetActiveApp()
	logMessage := fmt.Sprintf("%d %s %s %d", time.Now().Unix(), appName, bundle, pid)
	fmt.Println(logMessage)
}

func printLogs(activeAppDurationMap map[string]Activity) {
	for _, v := range activeAppDurationMap {
		fmt.Println(v.name, v.duration)
	}
}

// log app name and duration activity
func logAppActivity(activeAppDurationMap map[string]Activity) {
	appName, bundle, _ := robotgo.GetActiveApp()

	// if appName not in map init the record
	_, ok := activeAppDurationMap[appName]
	if !ok {
		activeAppDurationMap[appName] = Activity{
			name:     bundle,
			start:    time.Now(),
			end:      time.Now(),
			duration: 0,
		}
		return
	}

	// update duration and end timestamp
	end := time.Now()
	activeAppDurationMap[appName] = Activity{
		name:     activeAppDurationMap[appName].name,
		start:    activeAppDurationMap[appName].start,
		end:      end,
		duration: end.Sub(activeAppDurationMap[appName].start),
	}
}

// concrete methods for screen monitor
func (sMonitor *ScreenMonitor) Start(ctx context.Context) {
	if sMonitor.state != StateStopped {
		return
	}

	sMonitor.state = StateRunning
	ticker := time.NewTicker(sMonitor.config.tickerDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("#########################")
			printLogs(sMonitor.logs)
			fmt.Println("#########################")

			// stop monitor
			sMonitor.Stop()
			fmt.Printf("Monitor state: %s", sMonitor.state.String())
			return
		case <-ticker.C:
			if sMonitor.state != StateRunning {
				continue
			} // honors Pause

			pumpEvents()

			// save screenshots
			if sMonitor.config.screenshot {
				screenshotAndStore()
			}

			if sMonitor.config.appActivity {
				logAppActivity(sMonitor.logs)
			}

			// save logs to file
			if sMonitor.config.log {
				saveLogsToFile()
			}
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

func CreateNewScreenMonitor(config MonitorConfig) Monitor {
	var monitor Monitor = &ScreenMonitor{state: StateStopped, config: config, logs: make(map[string]Activity)}
	return monitor
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var monitorConifg MonitorConfig = MonitorConfig{screenshot: false, appActivity: true, log: false, tickerDuration: 2 * time.Second}
	var m Monitor = CreateNewScreenMonitor(monitorConifg)
	m.Start(ctx)
}
