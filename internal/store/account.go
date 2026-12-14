package store

import (
	"database/sql"
	"errors"
)

// Account returns ErrNotFound until it is created.
func (s Store) Account() (Account, error) {
	var account Account
	err := s.db.QueryRow(`SELECT username, password_hash FROM account`).Scan(&account.Username, &account.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}

	return account, err
}

func (s Store) CreateAccount(account Account) error {
	result, err := s.db.Exec(`INSERT OR IGNORE INTO account VALUES (1, ?, ?)`, account.Username, account.PasswordHash)
	if err := changed(result, err); errors.Is(err, ErrNotFound) {
		return ErrAccountExists
	} else {
		return err
	}
}

func (s Store) SetPasswordHash(hash []byte) error {
	return changed(s.db.Exec(`UPDATE account SET password_hash = ?`, hash))
}

func (s Store) RemoveAccount() error {
	_, err := s.db.Exec(`DELETE FROM account`)
	return err
}
