// Package store keeps the spaces and their to-dos.
package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Store struct {
	db *sql.DB
}

func Open(path string) (Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return Store{}, fmt.Errorf("database: %w", err)
	}

	// SQLite has one writer, one connection saves us from "database is locked".
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return Store{}, fmt.Errorf("database %s: %w", path, err)
	}

	return Store{db: db}, nil
}

// inTransaction saves everything the change did, or nothing.
func (s Store) inTransaction(change func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := change(tx); err != nil {
		return err
	}

	return tx.Commit()
}

func (s Store) Close() error {
	return s.db.Close()
}

// changed turns a change of no rows into ErrNotFound.
func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err == nil && rows == 0 {
		return ErrNotFound
	}

	return err
}

// named tells a taken name apart from a broken database.
func named(err error) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrNameTaken
	}
	return err
}

func toTime(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}
