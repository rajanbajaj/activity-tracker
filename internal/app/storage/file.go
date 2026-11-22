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

func (fStore *fileStore) Save(a activity.Activity) error {
	f, err := os.OpenFile(fStore.filePath, fStore.mode, 0644)
	if err != nil {
		return err
	}

	currTime := time.Now().Format(time.RFC3339)
	fmt.Fprintf(f, "%s %s %s %s %s %s %s %s\n", a.Id, currTime, a.Bundle, a.Name, a.Title, a.Start.Format(time.RFC3339), a.End.Format(time.RFC3339), a.Duration.Seconds())

	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	return nil
}
