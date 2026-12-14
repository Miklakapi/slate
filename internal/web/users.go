package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Miklakapi/slate/internal/store"
)

type userResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Archived bool   `json:"archived"`
}

// users are listed to everybody, the page shows who changed what.
func (l login) users(w http.ResponseWriter, _ *http.Request, _ store.User) {
	users, err := l.store.Users()
	if err != nil {
		fail(w, "users not read", err)
		return
	}

	list := []userResponse{}
	for _, user := range users {
		list = append(list, userResponse{ID: user.ID, Username: user.Username, Archived: user.Archived})
	}

	respond(w, list)
}

func (l login) addUser(w http.ResponseWriter, r *http.Request, _ store.User) {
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

	_, err := l.store.AddUser(username, hash)
	saved(w, err)
}

func (l login) resetPassword(w http.ResponseWriter, r *http.Request, _ store.User) {
	l.withTemporaryPassword(w, r, l.store.ResetPassword)
}

func (l login) restoreUser(w http.ResponseWriter, r *http.Request, _ store.User) {
	l.withTemporaryPassword(w, r, l.store.RestoreUser)
}

func (l login) archiveUser(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	saved(w, l.store.ArchiveUser(id))
}

func (l login) withTemporaryPassword(w http.ResponseWriter, r *http.Request, save func(int64, []byte) error) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	given, ok := decode[struct{ Password string }](w, r)
	if !ok {
		return
	}
	hash, ok := hashPassword(w, given.Password)
	if !ok {
		return
	}

	saved(w, save(id, hash))
}

// saved answers a change, with the reason when it was refused.
func saved(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, store.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, store.ErrNameTaken):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		fail(w, "not saved", err)
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
	}

	return id, err == nil
}
