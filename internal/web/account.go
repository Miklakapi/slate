package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/Miklakapi/slate/internal/store"
)

const minPassword = 8

// account tells the page whether to ask for a login or to create the account.
func (l login) account(w http.ResponseWriter, _ *http.Request) {
	_, err := l.store.Account()
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		fail(w, "account not read", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"exists": err == nil})
}

// createAccount works only once, on the first visit.
func (l login) createAccount(w http.ResponseWriter, r *http.Request) {
	given, ok := decode[credentials](w, r)
	if !ok {
		return
	}

	username := strings.TrimSpace(given.Username)
	if username == "" {
		http.Error(w, "a username is required", http.StatusBadRequest)
		return
	}
	hash, ok := hashPassword(w, given.Password)
	if !ok {
		return
	}

	err := l.store.CreateAccount(store.Account{Username: username, PasswordHash: hash})
	if errors.Is(err, store.ErrAccountExists) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		fail(w, "account not created", err)
		return
	}

	l.start(w, r)
}

// changePassword logs out every other browser.
func (l login) changePassword(w http.ResponseWriter, r *http.Request) {
	given, ok := decode[struct{ Password, NewPassword string }](w, r)
	if !ok {
		return
	}

	account, err := l.store.Account()
	if err != nil {
		fail(w, "password not changed", err)
		return
	}
	// Not 401, the page would take it for an ended session and send the request again.
	if !l.verify(w, r, account, credentials{account.Username, given.Password}, http.StatusForbidden) {
		return
	}

	hash, ok := hashPassword(w, given.NewPassword)
	if !ok {
		return
	}
	if err := l.store.SetPasswordHash(hash); err != nil {
		fail(w, "password not changed", err)
		return
	}

	l.start(w, r)
}

// hashPassword answers itself when the password cannot be used.
func hashPassword(w http.ResponseWriter, password string) ([]byte, bool) {
	if len(password) < minPassword {
		http.Error(w, "the password needs at least 8 characters", http.StatusBadRequest)
		return nil, false
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "the password is too long", http.StatusBadRequest)
		return nil, false
	}

	return hash, true
}
