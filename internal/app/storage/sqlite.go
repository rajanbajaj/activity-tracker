package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/activity-tracker/internal/app/activity"
	_ "github.com/mattn/go-sqlite3"
)

type sqliteStore struct {
	DB *sql.DB
}

func NewSqliteConn(filename string) (*sqliteStore, error) {
	if err := os.MkdirAll("./out", 0755); err != nil {
		return nil, err
	}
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
		db.Close()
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
	return err
}

type AppTotal struct {
	Bundle, Name string
	Duration     time.Duration
}

// AppTotals combines saved sessions across window titles, longest first.
func (store *sqliteStore) AppTotals(ctx context.Context) ([]AppTotal, error) {
	rows, err := store.DB.QueryContext(ctx, `SELECT bundle, app_name,
 SUM(CAST(ROUND(duration * 1000000000) AS INTEGER)) AS nanos
 FROM activities GROUP BY bundle, app_name
 ORDER BY nanos DESC, app_name COLLATE NOCASE, app_name, bundle`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []AppTotal
	for rows.Next() {
		var total AppTotal
		if err := rows.Scan(&total.Bundle, &total.Name, &total.Duration); err != nil {
			return nil, err
		}
		result = append(result, total)
	}
	return result, rows.Err()
}
