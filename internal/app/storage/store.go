package storage

import "github.com/activity-tracker/internal/app/activity"

type StoreType int

const (
	File StoreType = iota
	Sqlite
)

type IStore interface {
	Save(a activity.Activity) error
}
