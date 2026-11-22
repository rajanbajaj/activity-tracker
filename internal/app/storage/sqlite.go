package storage

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/activity-tracker/internal/app/activity"
	_ "github.com/mattn/go-sqlite3"
)

type sqliteStore struct {
	DB *sql.DB
}

func NewSqliteConn(filename string) (*sqliteStore, error) {
	// create a new sqliteStore
	dsn := fmt.Sprintf("./out/%s?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=ON", filename)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	// create activity table if not exists
	_, err = db.ExecContext(
		context.Background(),
		`CREATE TABLE IF NOT EXISTS activities (
			id TEXT PRIMARY KEY NOT NULL, 
			created_at TEXT, 
			bundle TEXT NOT NULL, 
			app_name TEXT NOT NULL,
			title TEXT NOT NULL,
			start INTEGER NOT NULL,
			end INTEGER NOT NULL,
			duration INTEGER NOT NULL
		)`,
	)
	if err != nil {
		return nil, err
	}

	store := &sqliteStore{
		DB: db,
	}
	return store, err
}

func (store *sqliteStore) Save(a activity.Activity) error {
	currTime := time.Now()
	insertSQL := `INSERT INTO activities (id, created_at, bundle, app_name, title, start, end, duration) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := store.DB.Exec(insertSQL, a.Id, currTime, a.Bundle, a.Name, a.Title, a.Start, a.End, a.Duration.Seconds())
	if err != nil {
		log.Fatal(err)
	}

	return nil
}
