package storage

import "github.com/activity-tracker/internal/app/activity"

type IStore interface {
	Get(id string) (activity.Activity, error)
	GetAll() ([]activity.Activity, error)
	Save(a activity.Activity) error
	SaveMany(a []activity.Activity) error
}
