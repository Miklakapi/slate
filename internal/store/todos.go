package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

const selectTodos = `
	SELECT id, space_id, COALESCE(parent_id, 0),
	       COALESCE((SELECT title FROM todos AS parent WHERE parent.id = todos.parent_id), ''),
	       title, description,
	       EXISTS (SELECT 1 FROM stars WHERE todo_id = todos.id AND user_id = ?1),
	       done, archived
	FROM todos `

// AddTodo puts a to-do at the end of its space. With a parent it takes the space of the parent.
func (s Store) AddTodo(todo Todo) (int64, error) {
	title := oneLine(todo.Title)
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
		if err := hasSpace(tx, todo.SpaceID); err != nil {
			return err
		}

		result, err := tx.Exec(`
			INSERT INTO todos (space_id, parent_id, title, description, position, updated)
			SELECT ?, NULLIF(?, 0), ?, ?, COALESCE(MAX(position), 0) + 1, 0 FROM todos`,
			todo.SpaceID, todo.ParentID, title, todo.Description)
		if err != nil {
			return err
		}

		id, err = result.LastInsertId()
		return err
	})

	return id, err
}

// Todos are the to-dos of a space, children among them, as the user sees them.
func (s Store) Todos(user, spaceID int64) ([]Todo, error) {
	return s.list(user, `WHERE space_id = ?2 AND archived = 0 ORDER BY position, id`, spaceID)
}

// Found are the to-dos outside the archive that the query asks for, with their children.
func (s Store) Found(user int64, query Query) ([]Todo, error) {
	const found = `
		SELECT id FROM todos
		WHERE archived = 0 AND parent_id IS NULL
		  AND (?2 = 0 OR space_id = ?2)
		  AND (?3 = '' OR ` + matching + ` OR EXISTS (
		      SELECT 1 FROM todos AS child WHERE child.parent_id = todos.id AND child.archived = 0 AND ` + matching + `))
		  AND (?4 OR done = 0)`

	return s.list(user, `WHERE archived = 0 AND (id IN (`+found+`) OR parent_id IN (`+found+`)) ORDER BY position, id`,
		query.SpaceID, query.Search, query.Done)
}

// Picked are the to-dos with these IDs, archived ones too, with their children.
// A to-do outside the archive comes without the children that are in it.
func (s Store) Picked(user int64, ids []int64) ([]Todo, error) {
	wanted, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}

	return s.list(user, `
		WHERE id IN (SELECT value FROM json_each(?2))
		   OR parent_id IN (SELECT value FROM json_each(?2))
		      AND (archived = 0 OR (SELECT archived FROM todos AS parent WHERE parent.id = todos.parent_id) > 0)
		ORDER BY position, id`, string(wanted))
}

// Starred are the to-dos of all spaces that the user works on.
func (s Store) Starred(user int64) ([]Todo, error) {
	return s.list(user, `WHERE id IN (SELECT todo_id FROM stars WHERE user_id = ?1) AND parent_id IS NULL AND done = 0 AND archived = 0 ORDER BY space_id, position, id`)
}

// Added are the newest of the to-dos still to be done.
func (s Store) Added(user int64, limit int) ([]Todo, error) {
	return s.list(user, `WHERE done = 0 AND archived = 0 ORDER BY id DESC LIMIT ?2`, limit)
}

// Changed are the ones still to be done whose text was edited last.
func (s Store) Changed(user int64, limit int) ([]Todo, error) {
	return s.list(user, `WHERE done = 0 AND archived = 0 AND updated > 0 ORDER BY updated DESC, id DESC LIMIT ?2`, limit)
}

// EditTodo changes the text.
func (s Store) EditTodo(id int64, title, description string, at time.Time) error {
	title = oneLine(title)
	if title == "" {
		return ErrNoTitle
	}

	old, err := active(s.db, id)
	if err != nil || (old.Title == title && old.Description == description) {
		return err
	}

	_, err = s.db.Exec(`UPDATE todos SET title = ?, description = ?, updated = ? WHERE id = ?`,
		title, description, at.Unix(), id)
	return err
}

// SetDone ticks a to-do with all its children. Unticking a child unticks its parent.
func (s Store) SetDone(id int64, done bool) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		if _, err := active(tx, id); err != nil {
			return err
		}

		if !done {
			return reopen(tx, id)
		}

		_, err := tx.Exec(`UPDATE todos SET done = 1 WHERE (id = ?1 OR parent_id = ?1) AND archived = 0`, id)
		return err
	})
}

// Finish ticks one to-do. Unlike SetDone it never ticks children along, which
// would lose the record of those that were done.
func (s Store) Finish(id int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		if _, err := active(tx, id); err != nil {
			return err
		}

		var open bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM todos WHERE parent_id = ? AND done = 0 AND archived = 0)`, id).Scan(&open); err != nil {
			return err
		}
		if open {
			return ErrOpenChild
		}

		_, err := tx.Exec(`UPDATE todos SET done = 1 WHERE id = ?`, id)
		return err
	})
}

func (s Store) SetStarred(user, id int64, starred bool) error {
	todo, err := active(s.db, id)
	if err != nil {
		return err
	}
	if starred && todo.ParentID != 0 {
		return ErrSubtaskStar
	}

	query := `DELETE FROM stars WHERE user_id = ? AND todo_id = ?`
	if starred {
		query = `INSERT OR IGNORE INTO stars (user_id, todo_id) VALUES (?, ?)`
	}

	_, err = s.db.Exec(query, user, id)
	return err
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
			if !todo.Done {
				if err := reopen(tx, parentID); err != nil {
					return err
				}
			}
		}

		if err := hasSpace(tx, spaceID); err != nil {
			return err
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

func (s Store) list(user int64, clause string, args ...any) ([]Todo, error) {
	rows, err := s.db.Query(selectTodos+clause, append([]any{user}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := []Todo{}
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

func find(db querier, user, id int64) (Todo, error) {
	todo, err := scanTodo(db.QueryRow(selectTodos+`WHERE id = ?2`, user, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrNotFound
	}

	return todo, err
}

// active finds a to-do that can be changed. The archive is history and stays as it is.
func active(db querier, id int64) (Todo, error) {
	// Whose stars it has does not matter for a change.
	todo, err := find(db, 0, id)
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

func hasSpace(db querier, id int64) error {
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM spaces WHERE id = ?)`, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

// reopen unticks a to-do and its parent.
func reopen(tx *sql.Tx, id int64) error {
	_, err := tx.Exec(`UPDATE todos SET done = 0 WHERE id = ?1 OR id = (SELECT parent_id FROM todos WHERE id = ?1)`, id)
	return err
}

func scanTodo(row interface{ Scan(...any) error }) (Todo, error) {
	var todo Todo
	var archived int64

	err := row.Scan(&todo.ID, &todo.SpaceID, &todo.ParentID, &todo.ParentTitle, &todo.Title, &todo.Description, &todo.Starred,
		&todo.Done, &archived)
	todo.Archived = toTime(archived)

	return todo, err
}
