package store

import (
	"database/sql"
	"errors"
)

// HasAccount is false until somebody can log in: before the first visit and after a reset.
func (s Store) HasAccount() (bool, error) {
	var exists bool
	err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE length(password_hash) > 0)`).Scan(&exists)
	return exists, err
}

// CreateAccount makes the first user, or gives it a new login after a reset,
// so its to-dos stay with it.
func (s Store) CreateAccount(username string, hash []byte) (User, error) {
	var user User
	err := s.inTransaction(func(tx *sql.Tx) error {
		var exists bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE length(password_hash) > 0)`).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrAccountExists
		}

		user = User{Username: username, PasswordHash: hash}
		return tx.QueryRow(`
			INSERT INTO users (id, username, password_hash)
			VALUES ((SELECT MIN(id) FROM users), ?1, ?2)
			ON CONFLICT (id) DO UPDATE SET username = ?1, password_hash = ?2
			RETURNING id`, username, hash).Scan(&user.ID)
	})

	return user, err
}

func (s Store) User(id int64) (User, error) {
	return s.user(`WHERE id = ?`, id)
}

func (s Store) UserByName(username string) (User, error) {
	return s.user(`WHERE username = ?`, username)
}

func (s Store) SetPasswordHash(user int64, hash []byte) error {
	return changed(s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, user))
}

// ResetPasswords lets the next visit create the login again.
func (s Store) ResetPasswords() error {
	_, err := s.db.Exec(`UPDATE users SET password_hash = x''`)
	return err
}

func (s Store) user(clause string, arg any) (User, error) {
	var user User
	err := s.db.QueryRow(`SELECT id, username, password_hash FROM users `+clause, arg).
		Scan(&user.ID, &user.Username, &user.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}

	return user, err
}
