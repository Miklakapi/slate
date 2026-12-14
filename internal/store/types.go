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

	ErrAdminReady = errors.New("the admin already has a password")
	ErrNameTaken  = errors.New("the name is taken")
)

type User struct {
	ID           int64
	Username     string
	PasswordHash []byte
	Temporary    bool // The password has to be changed.
	Archived     bool
}

// AdminID is the user who manages the others.
const AdminID = 1

func (u User) Admin() bool {
	return u.ID == AdminID
}

// Stamp is who changes something, and when.
type Stamp struct {
	User int64
	At   time.Time
}

type Space struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Todo struct {
	ID          int64  `json:"id"`
	SpaceID     int64  `json:"spaceId"`
	ParentID    int64  `json:"parentId,omitzero"` // 0 means it has no parent.
	ParentTitle string `json:"parentTitle,omitzero"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Starred     bool   `json:"starred"` // By the user who asks.

	// A zero time or user means it has not happened.
	Created    time.Time `json:"created"`
	Updated    time.Time `json:"updated"`
	Done       time.Time `json:"done,omitzero"`
	Archived   time.Time `json:"archived,omitzero"`
	Opened     time.Time `json:"opened,omitzero"`
	CreatedBy  int64     `json:"createdBy"`
	UpdatedBy  int64     `json:"updatedBy"`
	DoneBy     int64     `json:"doneBy,omitzero"`
	ArchivedBy int64     `json:"archivedBy,omitzero"`
}

type Version struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Replaced    time.Time `json:"replaced"`
	ReplacedBy  int64     `json:"replacedBy"`
}
