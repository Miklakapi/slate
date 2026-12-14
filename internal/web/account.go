package web

import (
	"errors"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/Miklakapi/slate/internal/store"
)

const minPassword = 8

// account tells the page whether the admin still needs a password.
func (l login) account(w http.ResponseWriter, _ *http.Request) {
	ready, err := l.store.AdminReady()
	if err != nil {
		fail(w, "account not read", err)
		return
	}

	respond(w, map[string]bool{"ready": ready})
}

// setUp works only while the admin has no password.
func (l login) setUp(w http.ResponseWriter, r *http.Request) {
	given, ok := decode[struct{ Password string }](w, r)
	if !ok {
		return
	}
	hash, ok := hashPassword(w, given.Password)
	if !ok {
		return
	}

	admin, err := l.store.SetUpAdmin(hash)
	if errors.Is(err, store.ErrAdminReady) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		fail(w, "password not set", err)
		return
	}

	l.start(w, r, admin)
}

// me tells the page who is logged in.
func (l login) me(w http.ResponseWriter, _ *http.Request, user store.User) {
	respond(w, map[string]any{
		"id":        user.ID,
		"username":  user.Username,
		"admin":     user.Admin(),
		"temporary": user.Temporary,
	})
}

func (l login) changePassword(w http.ResponseWriter, r *http.Request, user store.User) {
	given, ok := decode[struct{ Password, NewPassword string }](w, r)
	if !ok {
		return
	}

	// Not 401, the page would take it for an ended session and send the request again.
	if !l.verify(w, r, user, given.Password, http.StatusForbidden) {
		return
	}

	if given.NewPassword == given.Password {
		http.Error(w, "the new password is the same", http.StatusBadRequest)
		return
	}
	hash, ok := hashPassword(w, given.NewPassword)
	if !ok {
		return
	}
	if err := l.store.ChangePassword(user.ID, hash); err != nil {
		fail(w, "password not changed", err)
		return
	}

	user.PasswordHash = hash
	l.start(w, r, user)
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
