package web

import (
	"net/http"
	"strings"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/store"
)

type users struct {
	store store.Store
	auth  weblogin.Auth
}

type credentials struct{ Username, Password string }

type userResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Archived bool   `json:"archived"`
	TOTP     bool   `json:"totp"`
}

func (u users) list(r *http.Request, _ store.User) (any, error) {
	all, err := u.store.Users()
	if err != nil {
		return nil, err
	}

	list := []userResponse{}
	for _, user := range all {
		totp, err := u.auth.TOTPEnabled(r.Context(), sessionUserID(user))
		if err != nil {
			return nil, err
		}
		list = append(list, userResponse{ID: user.ID, Username: user.Username, Archived: user.Archived, TOTP: totp})
	}

	return list, nil
}

func (u users) add(r *http.Request, _ store.User) (any, error) {
	given, err := decode[credentials](r)
	if err != nil {
		return nil, err
	}

	username := strings.TrimSpace(given.Username)
	if username == "" {
		return nil, invalid("a username is required")
	}
	hash, err := weblogin.HashPassword(given.Password)
	if err != nil {
		return nil, err
	}

	id, err := u.store.AddUser(username, hash)
	return created{id}, err
}

func (u users) resetPassword(r *http.Request, _ store.User) (any, error) {
	return withTemporaryPassword(r, u.store.ResetPassword)
}

func (u users) restore(r *http.Request, _ store.User) (any, error) {
	return withTemporaryPassword(r, u.store.RestoreUser)
}

func (u users) archive(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	if err := u.store.ArchiveUser(id); err != nil {
		return nil, err
	}

	// A restored user sets the second step up again.
	return nil, u.auth.DisableTOTP(r.Context(), sessionUserID(store.User{ID: id}))
}

// disableTOTP is for a user who lost the phone. The admin gives a password for their own one.
func (u users) disableTOTP(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	if id == store.AdminID {
		return nil, store.ErrNotFound
	}

	return nil, u.auth.DisableTOTP(r.Context(), sessionUserID(store.User{ID: id}))
}

func withTemporaryPassword(r *http.Request, save func(int64, []byte) error) (any, error) {
	id, given, err := input[struct{ Password string }](r)
	if err != nil {
		return nil, err
	}
	hash, err := weblogin.HashPassword(given.Password)
	if err != nil {
		return nil, err
	}

	return nil, save(id, hash)
}
