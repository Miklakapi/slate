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

	answer(w, map[string]bool{"ready": ready}, nil)
}

// setUp works only while the admin has no password.
func (l login) setUp(w http.ResponseWriter, r *http.Request) {
	// Refused before the hash, which is slow on purpose and anybody could ask for it.
	ready, err := l.store.AdminReady()
	if err == nil && ready {
		err = store.ErrAdminReady
	}
	if err != nil {
		answer(w, nil, err)
		return
	}

	given, err := decode[struct{ Password string }](r)
	if err != nil {
		answer(w, nil, err)
		return
	}
	hash, err := hashPassword(given.Password)
	if err != nil {
		answer(w, nil, err)
		return
	}

	admin, err := l.store.SetUpAdmin(hash)
	if err != nil {
		answer(w, nil, err)
		return
	}

	l.start(w, r, admin)
}

// me tells the page who is logged in.
func (l login) me(w http.ResponseWriter, _ *http.Request, user store.User) {
	answer(w, map[string]any{
		"id":        user.ID,
		"username":  user.Username,
		"admin":     user.Admin(),
		"temporary": user.Temporary,
	}, nil)
}

func (l login) changePassword(w http.ResponseWriter, r *http.Request, user store.User) {
	given, err := decode[struct{ Password, NewPassword string }](r)
	if err != nil {
		answer(w, nil, err)
		return
	}

	// Not 401, the page would take it for an ended session and send the request again.
	if !l.verify(w, r, user, given.Password, http.StatusForbidden) {
		return
	}

	if given.NewPassword == given.Password {
		answer(w, nil, invalid("the new password is the same"))
		return
	}
	hash, err := hashPassword(given.NewPassword)
	if err != nil {
		answer(w, nil, err)
		return
	}
	if err := l.store.ChangePassword(user.ID, hash); err != nil {
		fail(w, "password not changed", err)
		return
	}

	user.PasswordHash = hash
	l.start(w, r, user)
}

func hashPassword(password string) ([]byte, error) {
	if len(password) < minPassword {
		return nil, invalid("the password needs at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return nil, invalid("the password is too long")
	}

	return hash, err
}
