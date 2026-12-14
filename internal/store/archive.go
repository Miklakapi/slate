package store

import "database/sql"

// Archive takes a to-do with its children out of the way. It can be restored.
func (s Store) Archive(id int64, by Stamp) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		if _, err := active(tx, id); err != nil {
			return err
		}

		_, err := tx.Exec(`UPDATE todos SET archived = ?1, archived_by = ?2 WHERE (id = ?3 OR parent_id = ?3) AND archived = 0`,
			by.At.Unix(), by.User, id)
		return err
	})
}

// Wipe archives the finished to-dos of a space. A finished child stays with
// its unfinished parent, to show how far that one is.
func (s Store) Wipe(spaceID int64, by Stamp) error {
	_, err := s.db.Exec(`
		WITH finished AS (
			SELECT id FROM todos WHERE space_id = ?3 AND parent_id IS NULL AND done > 0 AND archived = 0
		)
		UPDATE todos SET archived = ?1, archived_by = ?2
		WHERE archived = 0 AND (id IN finished OR parent_id IN finished)`, by.At.Unix(), by.User, spaceID)
	return err
}

// Archived are the to-dos in the archive, the last archived first.
func (s Store) Archived(user int64) ([]Todo, error) {
	return s.list(user, `WHERE archived > 0 ORDER BY archived DESC, position, id`)
}

// Restore brings back a to-do, the children archived with it, and its parent.
func (s Store) Restore(id int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		todo, err := find(tx, 0, id)
		if err != nil || todo.Archived.IsZero() {
			return err
		}

		if _, err := tx.Exec(`
			UPDATE todos SET archived = 0, archived_by = NULL
			WHERE id = ?1 OR id = ?2 OR (parent_id = ?1 AND archived >= ?3)`,
			id, todo.ParentID, todo.Archived.Unix()); err != nil {
			return err
		}

		// An unfinished child cannot sit under a finished parent.
		if todo.ParentID != 0 && todo.Done.IsZero() {
			return reopen(tx, todo.ParentID)
		}
		return nil
	})
}

// DeleteTodo removes a to-do, its children and their history for good.
func (s Store) DeleteTodo(id int64) error {
	return changed(s.db.Exec(`DELETE FROM todos WHERE id = ?`, id))
}
