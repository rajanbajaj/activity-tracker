package collector

import (
	"context"
	"fmt"
	"log"
	"os"

	"time"
	"uuid"

	"github.com/activity-tracker/internal/app/activity"
	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/platform/desktop"
	"github.com/activity-tracker/internal/app/storage"
)

type Logs map[string]*activity.Activity

type appActivityCollector struct {
	lastActivity string
	Logs         Logs
	Activities   storage.IStore
	Config       config.MonitorConfig
}

// Factory method to create and return appActivityTracker
func NewAppActivityCollector(logs Logs, config config.MonitorConfig) ICollector {
	collector := &appActivityCollector{}

	// set activity store based on monitor config
	switch config.StoreType {
	case storage.Sqlite:
		store, err := storage.NewSqliteConn("activities.db")
		if err != nil {
			log.Fatal(err)
		}
		collector.Activities = store
	default:
		collector.Activities = storage.NewFileStore("./out/activity.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY)
	}

	collector.Logs = logs
	collector.Config = config
	return collector
}

func (a *appActivityCollector) Collect(ctx context.Context) error {
	adapter := &desktop.RobotgoDesktopAdapter{}
	appName, bundle := adapter.GetActiveApp()
	title := adapter.GetActiveAppTitle()

	return a.record(bundle, appName, title, time.Now())
}

func (a *appActivityCollector) record(bundle, name, title string, now time.Time) error {
	key := fmt.Sprintf("%q/%q/%q", bundle, name, title)
	if key != a.lastActivity {
		if err := a.Flush(); err != nil {
			return err
		}
		a.lastActivity = key
		a.Logs[key] = &activity.Activity{Id: uuid.NewV4(), Bundle: bundle, Name: name, Title: title, Start: now}
	}
	cur := a.Logs[key]
	cur.Duration += a.Config.TickerDuration
	cur.End = cur.Start.Add(cur.Duration)
	return nil
}

func (a *appActivityCollector) Flush() error {
	last := a.Logs[a.lastActivity]
	if last == nil {
		return nil
	}
	if err := a.Activities.Save(*last); err != nil {
		return err
	}
	delete(a.Logs, a.lastActivity)
	a.lastActivity = ""
	return nil
}
