package store

import (
	"errors"
	"time"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrNoTitle   = errors.New("a title is required")
	ErrTooDeep   = errors.New("a to-do with a parent cannot have children")
	ErrWrongName = errors.New("the name does not match")

	ErrAccountExists = errors.New("the account already exists")
)

type User struct {
	ID           int64
	Username     string
	PasswordHash []byte
}

// Stamp is who changes something, and when.
type Stamp struct {
	User int64
	At   time.Time
}

type Space struct {
	ID    int64
	Name  string
	Color string
}

type Todo struct {
	ID          int64
	SpaceID     int64
	ParentID    int64 // 0 means it has no parent.
	Title       string
	Description string
	Starred     bool // By the user who asks.

	// A zero time or user means it has not happened.
	Created, Updated, Done, Archived, Opened time.Time
	CreatedBy, UpdatedBy, DoneBy, ArchivedBy int64
}

type Version struct {
	Title       string
	Description string
	Replaced    time.Time
	ReplacedBy  int64
}
