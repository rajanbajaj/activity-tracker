package collector

import (
	"context"
	"time"

	"github.com/activity-tracker/internal/app/activity"
	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/platform/desktop"
	"github.com/activity-tracker/internal/app/storage"
)

type AppActivityCollector struct {
	Logs   map[string]activity.Activity
	Config config.MonitorConfig
}

func (a *AppActivityCollector) Collect(ctx context.Context) error {
	var desktop desktop.Desktop = &desktop.RobotgoDesktopAdapter{}
	appName, bundle := desktop.GetActiveApp()
	title := desktop.GetActiveAppTitle()

	// if appName not in map init the record
	_, ok := a.Logs[title]
	if !ok {
		a.Logs[title] = activity.Activity{
			Bundle:   bundle,
			Name:     appName,
			Title:    title,
			Start:    time.Now(),
			End:      time.Now(),
			Duration: a.Config.TickerDuration,
		}
		return nil
	}

	// update duration and end timestamp
	end := time.Now()
	a.Logs[title] = activity.Activity{
		Bundle:   a.Logs[title].Bundle,
		Name:     a.Logs[title].Name,
		Title:    a.Logs[title].Title,
		Start:    a.Logs[title].Start,
		End:      end,
		Duration: a.Logs[title].Duration + a.Config.TickerDuration,
	}

	// save logs to file if option selected
	if a.Config.SaveLogsToFile {
		var store storage.IStore = &storage.FileStore{}
		logs := []activity.Activity{}

		for _, v := range a.Logs {
			logs = append(logs, v)
		}

		store.SaveMany(logs)
	}

	return nil

}
