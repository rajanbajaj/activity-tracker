package storage

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/activity-tracker/internal/app/activity"
)

type fileStore struct {
	filePath string
	mode     int
}

func NewFileStore(filePath string, mode int) IStore {
	return &fileStore{filePath: filePath, mode: mode}
}

// TODO:
// 1. Make file name as YYYY_MM_DD_activity.log
// 2. For current day read old logs
// 3. Merge old logs with current logs (continuity)
// 4. Save the aggregated logs for the day
// goal: each day activity has separate log files aggregated through out the day
// future: save granual logs for analytics and calendar slots filling
func (fStore *fileStore) SaveMany(a []activity.Activity) error {
	// f, err := os.OpenFile("./out/activity.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	// if err != nil {
	// 	return err
	// }

	// currTime := time.Now().Format(time.RFC3339)
	// for _, v := range a {
	// 	fmt.Fprintf(f, "%s %s %s %s %s %s %s\n", currTime, v.Bundle, v.Name, v.Title, v.Start.Format(time.RFC3339), v.End.Format(time.RFC3339), v.Duration)
	// }

	// if err := f.Close(); err != nil {
	// 	log.Fatal(err)
	// }
	return nil
}

func (fStore *fileStore) Save(a activity.Activity) error {
	f, err := os.OpenFile(fStore.filePath, fStore.mode, 0644)
	if err != nil {
		return err
	}

	currTime := time.Now().Format(time.RFC3339)
	fmt.Fprintf(f, "%s %s %s %s %s %s %s %s\n", a.Id, currTime, a.Bundle, a.Name, a.Title, a.Start.Format(time.RFC3339), a.End.Format(time.RFC3339), a.Duration)

	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	return nil
}

// TODO
func (fStore *fileStore) Get(id string) (activity.Activity, error) {
	a := activity.Activity{}
	return a, nil
}

// TODO
func (fStore *fileStore) GetAll() ([]activity.Activity, error) {
	return []activity.Activity{}, nil
}
