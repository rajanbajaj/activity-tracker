package storage

import "github.com/activity-tracker/internal/app/activity"

type IStore interface {
	Save(a activity.Activity) error
}
