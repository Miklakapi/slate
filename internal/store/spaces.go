package store

import (
	"database/sql"
	"strings"
)

// AddSpace puts a space after the others.
func (s Store) AddSpace(name, color string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, ErrNoTitle
	}

	result, err := s.db.Exec(`
		INSERT INTO spaces (name, color, position)
		SELECT ?, ?, COALESCE(MAX(position), 0) + 1 FROM spaces`, name, color)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (s Store) Spaces() ([]Space, error) {
	rows, err := s.db.Query(`SELECT id, name, color FROM spaces ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var spaces []Space
	for rows.Next() {
		var space Space
		if err := rows.Scan(&space.ID, &space.Name, &space.Color); err != nil {
			return nil, err
		}
		spaces = append(spaces, space)
	}

	return spaces, rows.Err()
}

func (s Store) EditSpace(space Space) error {
	name := strings.TrimSpace(space.Name)
	if name == "" {
		return ErrNoTitle
	}

	return changed(s.db.Exec(`UPDATE spaces SET name = ?, color = ? WHERE id = ?`, name, space.Color, space.ID))
}

// ReorderSpaces puts the spaces in the order of their IDs.
func (s Store) ReorderSpaces(ids []int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		for position, id := range ids {
			if _, err := tx.Exec(`UPDATE spaces SET position = ? WHERE id = ?`, position, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// RemoveSpace removes only an empty space, so no to-do is lost with it.
func (s Store) RemoveSpace(id int64) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		var used bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM todos WHERE space_id = ?)`, id).Scan(&used); err != nil {
			return err
		}
		if used {
			return ErrNotEmpty
		}

		return changed(tx.Exec(`DELETE FROM spaces WHERE id = ?`, id))
	})
}
