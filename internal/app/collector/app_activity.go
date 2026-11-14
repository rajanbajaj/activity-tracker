package collector

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/activity-tracker/internal/app/activity"
	"github.com/activity-tracker/internal/app/config"
	"github.com/go-vgo/robotgo"
)

type AppActivityCollector struct {
	Logs   map[string]activity.Activity
	Config config.MonitorConfig
}

func (a *AppActivityCollector) Collect(ctx context.Context) error {
	appName, bundle, _ := robotgo.GetActiveApp()
	title := robotgo.GetTitle()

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
		f, err := os.OpenFile("./out/activity.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			log.Fatal(err)
		}

		currTime := time.Now().Format(time.RFC3339)
		for _, v := range a.Logs {
			fmt.Fprintf(f, "%s %s %s %s %s %s %s\n", currTime, v.Bundle, v.Name, v.Title, v.Start.Format(time.RFC3339), v.End.Format(time.RFC3339), v.Duration)
		}

		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}

	return nil

}
