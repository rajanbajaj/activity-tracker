package collector

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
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
	var desktop desktop.Desktop = &desktop.RobotgoDesktopAdapter{}
	appName, bundle := desktop.GetActiveApp()
	title := desktop.GetActiveAppTitle()

	// sanatized data
	sanatizedAppName := strings.ReplaceAll(appName, " ", "_")
	sanatizedBundle := strings.ReplaceAll(bundle, " ", "_")
	sanatizedTitle := strings.ReplaceAll(title, " ", "_")
	currActivity := fmt.Sprintf("%s_%s_%s", sanatizedBundle, sanatizedAppName, sanatizedTitle)

	// save last activty when last activity and curr activit not equal
	if a.lastActivity != "" && currActivity != a.lastActivity {
		if last, ok := a.Logs[a.lastActivity]; ok {
			// generate last activity unique id
			last.Id = uuid.NewV4()

			// store the last activity as unique row
			a.Activities.Save(*last)

			// delete the lastActivity from logs
			delete(a.Logs, a.lastActivity)
		}
	}

	a.lastActivity = currActivity

	if cur, ok := a.Logs[currActivity]; ok {
		// update existing entry
		cur.End = time.Now()
		cur.Duration += a.Config.TickerDuration
	} else {
		// create new entry
		a.Logs[currActivity] = &activity.Activity{
			Id:       uuid.Nil(),
			Bundle:   bundle,
			Name:     appName,
			Title:    title,
			Start:    time.Now(),
			End:      time.Now().Add(a.Config.TickerDuration),
			Duration: a.Config.TickerDuration,
		}
	}
	return nil
}
