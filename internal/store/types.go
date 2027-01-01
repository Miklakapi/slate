package store

import (
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("not found")
	ErrNoTitle     = errors.New("a title is required")
	ErrTooDeep     = errors.New("a to-do with a parent cannot have children")
	ErrSubtaskStar = errors.New("a subtask cannot be starred")
	ErrWrongName   = errors.New("the name does not match")
	ErrOpenChild   = errors.New("it has unfinished subtasks, tick them one by one")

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

// MCPToken is how the user knows a token, the token itself is not kept.
type MCPToken struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Space struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Left  int    `json:"left"` // Unfinished to-dos, subtasks not counted.
}

// Filter narrows the archive down to a page of it.
type Filter struct {
	Search  string // In titles and descriptions, of subtasks too.
	SpaceID int64  // 0 means every space.
	Page    int    // From 1.
	Size    int    // Entries on a page, 0 means the default.
}

// Query narrows down the to-dos outside the archive.
type Query struct {
	Search  string // In titles and descriptions, of subtasks too.
	SpaceID int64  // 0 means every space.
	Done    bool   // The finished ones too.
}

// Archive is one page of the archive: its entries, newest first, with their subtasks.
type Archive struct {
	Todos []Todo `json:"todos"`
	Page  int    `json:"page"`
	Pages int    `json:"pages"`
}

type Todo struct {
	ID          int64  `json:"id"`
	SpaceID     int64  `json:"spaceId"`
	ParentID    int64  `json:"parentId,omitzero"` // 0 means it has no parent.
	ParentTitle string `json:"parentTitle,omitzero"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Starred     bool   `json:"starred"` // By the user who asks.
	Done        bool   `json:"done"`

	Archived time.Time `json:"-"` // Zero if it is not in the archive.
}
