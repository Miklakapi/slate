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

type Account struct {
	Username     string
	PasswordHash []byte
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
	Starred     bool

	// Zero means it has not happened.
	Created, Updated, Done, Archived, Opened time.Time
}

type Version struct {
	Title       string
	Description string
	Replaced    time.Time
}
