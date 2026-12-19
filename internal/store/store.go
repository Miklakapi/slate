// Package store keeps the spaces and their to-dos.
package store

import (
	"database/sql"
	"database/sql/driver"
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"

	"modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// SQLite itself ignores the case of ASCII letters only.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("fold", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		text, _ := args[0].(string)
		return strings.ToLower(text), nil
	})
}

type Store struct {
	db *sql.DB
}

func Open(path string) (Store, error) {
	// It holds password hashes and the key of the logins, so it is for its owner only.
	file, err := os.OpenFile(path, os.O_CREATE, 0o600)
	if err != nil {
		return Store{}, fmt.Errorf("database: %w", err)
	}
	file.Close()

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

// DB is for those who keep tables of their own in the same database.
func (s Store) DB() *sql.DB {
	return s.db
}

func (s Store) Close() error {
	return s.db.Close()
}

// oneLine keeps a title or a name from posing as more than one in a list.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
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
