package web

import (
	"context"
	"errors"
	"strconv"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/store"
)

// accounts tells weblogin about the users of Slate.
type accounts struct{ store store.Store }

func (a accounts) Check(_ context.Context, username, password string) (string, bool, error) {
	user, err := a.store.UserByName(username)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", false, err
	}

	return sessionUserID(user), weblogin.CheckPassword(user.PasswordHash, password), nil
}

// Stamp is the hash of the password, so changing, resetting or archiving ends the sessions.
func (a accounts) Stamp(_ context.Context, userID string) ([]byte, error) {
	user, err := a.user(userID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}

	return user.PasswordHash, err
}

// Ready is false until the admin has a password.
func (a accounts) Ready(context.Context) (bool, error) {
	return a.store.AdminReady()
}

func (a accounts) SetUp(_ context.Context, passwordHash []byte) (string, error) {
	admin, err := a.store.SetUpAdmin(passwordHash)
	if errors.Is(err, store.ErrAdminReady) {
		err = weblogin.ErrPasswordSet
	}

	return sessionUserID(admin), err
}

func (a accounts) user(sessionUserID string) (store.User, error) {
	id, err := strconv.ParseInt(sessionUserID, 10, 64)
	if err != nil {
		return store.User{}, store.ErrNotFound
	}

	return a.store.User(id)
}

// weblogin knows users by text.
func sessionUserID(user store.User) string {
	return strconv.FormatInt(user.ID, 10)
}
