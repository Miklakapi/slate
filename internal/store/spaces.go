package store

import (
	"database/sql"
	"errors"
)

// AddSpace puts a space after the others.
func (s Store) AddSpace(name, color string) (int64, error) {
	name = oneLine(name)
	if name == "" {
		return 0, ErrNoTitle
	}

	result, err := s.db.Exec(`
		INSERT INTO spaces (name, color, position)
		SELECT ?, ?, COALESCE(MAX(position), 0) + 1 FROM spaces`, name, color)
	if err != nil {
		return 0, named(err)
	}

	return result.LastInsertId()
}

func (s Store) Spaces() ([]Space, error) {
	rows, err := s.db.Query(`
		SELECT id, name, color, (
			SELECT COUNT(*) FROM todos
			WHERE space_id = spaces.id AND parent_id IS NULL AND done = 0 AND archived = 0
		)
		FROM spaces ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := []Space{}
	for rows.Next() {
		var space Space
		if err := rows.Scan(&space.ID, &space.Name, &space.Color, &space.Left); err != nil {
			return nil, err
		}
		spaces = append(spaces, space)
	}

	return spaces, rows.Err()
}

func (s Store) EditSpace(space Space) error {
	name := oneLine(space.Name)
	if name == "" {
		return ErrNoTitle
	}

	result, err := s.db.Exec(`UPDATE spaces SET name = ?, color = ? WHERE id = ?`, name, space.Color, space.ID)
	return changed(result, named(err))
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

// RemoveSpace deletes a space with everything in it, for good. It asks for the name
// of the space, so it cannot happen by accident.
func (s Store) RemoveSpace(id int64, name string) error {
	return s.inTransaction(func(tx *sql.Tx) error {
		var actual string
		err := tx.QueryRow(`SELECT name FROM spaces WHERE id = ?`, id).Scan(&actual)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if name != actual {
			return ErrWrongName
		}

		if _, err := tx.Exec(`DELETE FROM todos WHERE space_id = ?`, id); err != nil {
			return err
		}
		_, err = tx.Exec(`DELETE FROM spaces WHERE id = ?`, id)
		return err
	})
}
