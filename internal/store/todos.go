package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

const selectTodos = `
	SELECT id, space_id, COALESCE(parent_id, 0), title, description, starred,
	       created, updated, done, archived, opened
	FROM todos `

// AddTodo puts a to-do at the end of its space. With a parent it takes the space of the parent.
func (s Store) AddTodo(todo Todo, now time.Time) (int64, error) {
	title := strings.TrimSpace(todo.Title)
	if title == "" {
		return 0, ErrNoTitle
	}

	var id int64
	err := s.inTransaction(func(tx *sql.Tx) error {
		if todo.ParentID != 0 {
			parent, err := parentFor(tx, todo.ParentID)
			if err != nil {
				return err
			}
			todo.SpaceID = parent.SpaceID

			// A new child means the parent is not finished.
			if err := reopen(tx, parent.ID); err != nil {
				return err
			}
		}

		result, err := tx.Exec(`
			INSERT INTO todos (space_id, parent_id, title, description, position, created, updated)
			SELECT ?1, NULLIF(?2, 0), ?3, ?4, COALESCE(MAX(position), 0) + 1, ?5, ?5 FROM todos`,
			todo.SpaceID, todo.ParentID, title, todo.Description, now.Unix())
		if err != nil {
			return err
		}

		id, err = result.LastInsertId()
		return err
	})

	return id, err
}

// Todos are the to-dos of a space, children among them.
func (s Store) Todos(spaceID int64) ([]Todo, error) {
	return s.list(`WHERE space_id = ? AND archived = 0 ORDER BY position, id`, spaceID)
}

// Starred are the to-dos of all spaces that the user works on.
func (s Store) Starred() ([]Todo, error) {
	return s.list(`WHERE starred AND archived = 0 ORDER BY space_id, position, id`)
}

// Recent are the last added or edited ones.
func (s Store) Recent(limit int) ([]Todo, error) {
	return s.list(`WHERE archived = 0 ORDER BY updated DESC, id DESC LIMIT ?`, limit)
}

// OpenTodo returns a to-do, also an archived one, and remembers that it was read.
func (s Store) OpenTodo(id int64, now time.Time) (Todo, error) {
	if _, err := s.db.Exec(`UPDATE todos SET opened = ? WHERE id = ?`, now.Unix(), id); err != nil {
		return Todo{}, err
	}

	return find(s.db, id)
}

// EditTodo changes the text and keeps the previous one.
func (s Store) EditTodo(id int64, title, description string, now time.Time) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrNoTitle
	}

	return s.inTransaction(func(tx *sql.Tx) error {
		old, err := active(tx, id)
		if err != nil || (old.Title == title && old.Description == description) {
			return err
		}

		if _, err := tx.Exec(`INSERT INTO versions (todo_id, title, description, replaced) VALUES (?, ?, ?, ?)`,
			id, old.Title, old.Description, now.Unix()); err != nil {
			return err
		}

		_, err = tx.Exec(`UPDATE todos SET title = ?, description = ?, updated = ? WHERE id = ?`,
			title, description, now.Unix(), id)
		return err
	})
}

// Versions are the previous texts of a to-do, the newest first.
func (s Store) Versions(id int64) ([]Version, error) {
	rows, err := s.db.Query(`SELECT title, description, replaced FROM versions WHERE todo_id = ? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []Version
	for rows.Next() {
		var version Version
		var replaced int64
		if err := rows.Scan(&version.Title, &version.Description, &replaced); err != nil {
			return nil, err
		}
		version.Replaced = toTime(replaced)
		versions = append(versions, version)
	}

	return versions, rows.Err()
}

// SetDone ticks a to-do with all its children. Unticking a child unticks its parent.
func (s Store) SetDone(id int64, done bool, now time.Time) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		if _, err := active(tx, id); err != nil {
			return err
		}

		if !done {
			return reopen(tx, id)
		}

		_, err := tx.Exec(`UPDATE todos SET done = ?1 WHERE (id = ?2 OR parent_id = ?2) AND done = 0 AND archived = 0`,
			now.Unix(), id)
		return err
	})
}

func (s Store) SetStarred(id int64, starred bool) error {
	return changed(s.db.Exec(`UPDATE todos SET starred = ? WHERE id = ? AND archived = 0`, starred, id))
}

// MoveTodo puts a to-do, with its children, at the end of a space or under a parent.
func (s Store) MoveTodo(id, spaceID, parentID int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		todo, err := active(tx, id)
		if err != nil {
			return err
		}

		if parentID != 0 {
			parent, err := parentFor(tx, parentID)
			if err != nil {
				return err
			}

			var hasChildren bool
			if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM todos WHERE parent_id = ?)`, id).Scan(&hasChildren); err != nil {
				return err
			}
			if hasChildren || parentID == id {
				return ErrTooDeep
			}

			spaceID = parent.SpaceID
			if todo.Done.IsZero() {
				if err := reopen(tx, parentID); err != nil {
					return err
				}
			}
		}

		if _, err := tx.Exec(`
			UPDATE todos SET space_id = ?, parent_id = NULLIF(?, 0), position = (SELECT MAX(position) + 1 FROM todos)
			WHERE id = ?`, spaceID, parentID, id); err != nil {
			return err
		}

		_, err = tx.Exec(`UPDATE todos SET space_id = ? WHERE parent_id = ?`, spaceID, id)
		return err
	})
}

// ReorderTodos puts the to-dos in the order of their IDs.
func (s Store) ReorderTodos(ids []int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		for position, id := range ids {
			if _, err := tx.Exec(`UPDATE todos SET position = ? WHERE id = ?`, position, id); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s Store) list(clause string, args ...any) ([]Todo, error) {
	rows, err := s.db.Query(selectTodos+clause, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		todo, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, rows.Err()
}

// Both a database and a transaction can be asked for one row.
type querier interface {
	QueryRow(query string, args ...any) *sql.Row
}

func find(db querier, id int64) (Todo, error) {
	todo, err := scanTodo(db.QueryRow(selectTodos+`WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrNotFound
	}

	return todo, err
}

// active finds a to-do that can be changed. The archive is history and stays as it is.
func active(db querier, id int64) (Todo, error) {
	todo, err := find(db, id)
	if err == nil && !todo.Archived.IsZero() {
		return Todo{}, ErrNotFound
	}

	return todo, err
}

func parentFor(db querier, id int64) (Todo, error) {
	parent, err := active(db, id)
	if err == nil && parent.ParentID != 0 {
		return Todo{}, ErrTooDeep
	}

	return parent, err
}

// reopen unticks a to-do and its parent.
func reopen(tx *sql.Tx, id int64) error {
	_, err := tx.Exec(`UPDATE todos SET done = 0 WHERE id = ?1 OR id = (SELECT parent_id FROM todos WHERE id = ?1)`, id)
	return err
}

func scanTodo(row interface{ Scan(...any) error }) (Todo, error) {
	var todo Todo
	var created, updated, done, archived, opened int64

	err := row.Scan(&todo.ID, &todo.SpaceID, &todo.ParentID, &todo.Title, &todo.Description, &todo.Starred,
		&created, &updated, &done, &archived, &opened)

	todo.Created, todo.Updated = toTime(created), toTime(updated)
	todo.Done, todo.Archived, todo.Opened = toTime(done), toTime(archived), toTime(opened)

	return todo, err
}
