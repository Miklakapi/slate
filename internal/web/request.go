package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/store"
)

// operation returns what to answer with, nil when there is nothing to say.
type operation func(*http.Request, store.User) (any, error)

// invalid is a request that cannot be done, with the reason.
type invalid string

func (e invalid) Error() string { return string(e) }

type created struct {
	ID int64 `json:"id"`
}

// read answers a request that changes nothing.
func read(do operation) userHandler {
	return func(w http.ResponseWriter, r *http.Request, user store.User) {
		body, err := do(r, user)
		answer(w, body, err)
	}
}

func answer(w http.ResponseWriter, body any, err error) {
	var reason invalid

	switch {
	case errors.As(err, &reason), errors.Is(err, store.ErrNoTitle), errors.Is(err, store.ErrTooDeep), errors.Is(err, store.ErrSubtaskStar), errors.Is(err, store.ErrWrongName), errors.Is(err, weblogin.ErrPasswordTooShort), errors.Is(err, weblogin.ErrPasswordTooLong):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, store.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, store.ErrNameTaken):
		http.Error(w, err.Error(), http.StatusConflict)
	case err != nil:
		fail(w, "request failed", err)
	case body == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(body)
	}
}

func decode[T any](r *http.Request) (T, error) {
	var given T
	if err := json.NewDecoder(r.Body).Decode(&given); err != nil {
		return given, invalid("invalid request")
	}

	return given, nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, invalid("invalid id")
	}

	return id, nil
}

// input reads the ID in the path and the body of a request.
func input[T any](r *http.Request) (int64, T, error) {
	var given T

	id, err := pathID(r)
	if err == nil {
		given, err = decode[T](r)
	}

	return id, given, err
}
