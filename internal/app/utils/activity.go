package utils

import (
	"fmt"
	"time"

	"github.com/activity-tracker/internal/app/activity"
)

func PrintLogs(activeAppDurationMap map[string]*activity.Activity) {
	for _, v := range activeAppDurationMap {
		fmt.Printf("%s %s %s %s %s %s\n", v.Bundle, v.Name, v.Title, v.Start.Format(time.RFC3339), v.End.Format(time.RFC3339), v.Duration)
	}
}
