package store

import (
	"database/sql"
	"errors"
)

const selectUsers = `SELECT id, username, password_hash, temporary, archived FROM users `

// AdminReady is false until the admin can log in: before the first visit and after a reset.
func (s Store) AdminReady() (bool, error) {
	admin, err := s.User(AdminID)
	return len(admin.PasswordHash) > 0, err
}

// SetUpAdmin sets the password of an admin that has none.
func (s Store) SetUpAdmin(hash []byte) (User, error) {
	err := changed(s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ? AND length(password_hash) = 0`, hash, AdminID))
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrAdminReady
	}
	if err != nil {
		return User{}, err
	}

	return s.User(AdminID)
}

// ResetAdmin lets the next visit set the password again.
func (s Store) ResetAdmin() error {
	_, err := s.db.Exec(`UPDATE users SET password_hash = x'' WHERE id = ?`, AdminID)
	return err
}

// AddUser creates a user with a temporary password.
func (s Store) AddUser(username string, hash []byte) (int64, error) {
	var id int64
	err := s.db.QueryRow(`
		INSERT INTO users (username, password_hash, temporary) VALUES (?, ?, 1)
		ON CONFLICT (username) DO NOTHING RETURNING id`, username, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNameTaken
	}

	return id, err
}

// Users are all of them, also the archived ones, to name the authors of old changes.
func (s Store) Users() ([]User, error) {
	rows, err := s.db.Query(selectUsers + `ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func (s Store) User(id int64) (User, error) {
	return scanUser(s.db.QueryRow(selectUsers+`WHERE id = ?`, id))
}

func (s Store) UserByName(username string) (User, error) {
	return scanUser(s.db.QueryRow(selectUsers+`WHERE username = ?`, username))
}

// ChangePassword is the user setting their own one.
func (s Store) ChangePassword(id int64, hash []byte) error {
	return changed(s.db.Exec(`UPDATE users SET password_hash = ?, temporary = 0 WHERE id = ?`, hash, id))
}

// ResetPassword gives another user a temporary password.
func (s Store) ResetPassword(id int64, hash []byte) error {
	return changed(s.db.Exec(`UPDATE users SET password_hash = ?, temporary = 1 WHERE id = ? AND id != ? AND archived = 0`,
		hash, id, AdminID))
}

// ArchiveUser takes away the login. The name stays in the history.
func (s Store) ArchiveUser(id int64) error {
	return changed(s.db.Exec(`UPDATE users SET password_hash = x'', archived = 1 WHERE id = ? AND id != ?`, id, AdminID))
}

// RestoreUser brings an archived user back with a temporary password.
func (s Store) RestoreUser(id int64, hash []byte) error {
	return changed(s.db.Exec(`UPDATE users SET password_hash = ?, temporary = 1, archived = 0 WHERE id = ? AND archived = 1`,
		hash, id))
}

func scanUser(row interface{ Scan(...any) error }) (User, error) {
	var user User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Temporary, &user.Archived)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}

	return user, err
}
