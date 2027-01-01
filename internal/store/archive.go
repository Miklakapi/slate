package store

import (
	"database/sql"
	"time"
)

// Archive takes a to-do with its children out of the way. It can be restored.
func (s Store) Archive(id int64, at time.Time) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		if _, err := active(tx, id); err != nil {
			return err
		}

		_, err := tx.Exec(`UPDATE todos SET archived = ?1 WHERE (id = ?2 OR parent_id = ?2) AND archived = 0`, at.Unix(), id)
		return err
	})
}

// Wipe archives the finished to-dos of a space. A finished child stays with
// its unfinished parent, to show how far that one is.
func (s Store) Wipe(spaceID int64, at time.Time) error {
	_, err := s.db.Exec(`
		WITH finished AS (
			SELECT id FROM todos WHERE space_id = ?2 AND parent_id IS NULL AND done = 1 AND archived = 0
		)
		UPDATE todos SET archived = ?1
		WHERE archived = 0 AND (id IN finished OR parent_id IN finished)`, at.Unix(), spaceID)
	return err
}

// matching tells whether the text of a to-do has what is searched for.
const matching = `
	instr(fold(title || char(10) || description), fold(?3))`

// An entry of the archive is a to-do that was not archived along with its parent.
const (
	entries = `
		FROM todos
		WHERE archived > 0
		  AND NOT EXISTS (SELECT 1 FROM todos AS parent WHERE parent.id = todos.parent_id AND parent.archived > 0)
		  AND (?2 = 0 OR space_id = ?2)
		  AND (?3 = '' OR ` + matching + ` OR EXISTS (
		      SELECT 1 FROM todos AS child WHERE child.parent_id = todos.id AND child.archived > 0 AND ` + matching + `))`
)

// How many entries one page of the archive holds, by default and at most.
const (
	pageSize    = 30
	maxPageSize = 300
)

// Archived is a page of the archive. A page past the end gives the last one.
func (s Store) Archived(user int64, filter Filter) (Archive, error) {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*)`+entries, 0, filter.SpaceID, filter.Search).Scan(&count); err != nil {
		return Archive{}, err
	}

	size := pageSize
	if filter.Size > 0 {
		size = min(filter.Size, maxPageSize)
	}

	archive := Archive{Pages: max(1, (count+size-1)/size)}
	archive.Page = min(max(1, filter.Page), archive.Pages)

	const newest = ` ORDER BY archived DESC, position, id`
	const onPage = newest + ` LIMIT ?4 OFFSET ?5`
	args := []any{filter.SpaceID, filter.Search, size, (archive.Page - 1) * size}

	found, err := s.list(user, `WHERE id IN (SELECT id`+entries+onPage+`)`+newest, args...)
	if err != nil {
		return Archive{}, err
	}

	children, err := s.list(user, `WHERE archived > 0 AND parent_id IN (SELECT id`+entries+onPage+`) ORDER BY position, id`, args...)
	archive.Todos = append(found, children...)

	return archive, err
}

// Restore brings back a to-do, the children archived with it, and its parent.
func (s Store) Restore(id int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		todo, err := find(tx, 0, id)
		if err != nil || todo.Archived.IsZero() {
			return err
		}

		if _, err := tx.Exec(`
			UPDATE todos SET archived = 0
			WHERE id = ?1 OR id = ?2 OR (parent_id = ?1 AND archived >= ?3)`,
			id, todo.ParentID, todo.Archived.Unix()); err != nil {
			return err
		}

		// An unfinished child cannot sit under a finished parent.
		if todo.ParentID != 0 && !todo.Done {
			return reopen(tx, todo.ParentID)
		}
		return nil
	})
}

// DeleteTodo removes a to-do and its children for good.
func (s Store) DeleteTodo(id int64) error {
	return changed(s.db.Exec(`DELETE FROM todos WHERE id = ?`, id))
}
