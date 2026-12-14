package web

import (
	"net/http"
	"time"

	"github.com/Miklakapi/slate/internal/store"
)

type spaces struct{ store store.Store }

type spaceFields struct{ Name, Color string }

func (s spaces) list(*http.Request, store.User) (any, error) {
	return s.store.Spaces()
}

func (s spaces) add(r *http.Request, _ store.User) (any, error) {
	given, err := decode[spaceFields](r)
	if err != nil {
		return nil, err
	}

	id, err := s.store.AddSpace(given.Name, given.Color)
	return created{id}, err
}

func (s spaces) edit(r *http.Request, _ store.User) (any, error) {
	id, given, err := input[spaceFields](r)
	if err != nil {
		return nil, err
	}

	return nil, s.store.EditSpace(store.Space{ID: id, Name: given.Name, Color: given.Color})
}

func (s spaces) reorder(r *http.Request, _ store.User) (any, error) {
	given, err := decode[struct{ IDs []int64 }](r)
	if err != nil {
		return nil, err
	}

	return nil, s.store.ReorderSpaces(given.IDs)
}

// remove needs the name of the space, typed by the user.
func (s spaces) remove(r *http.Request, _ store.User) (any, error) {
	id, given, err := input[struct{ Name string }](r)
	if err != nil {
		return nil, err
	}

	return nil, s.store.RemoveSpace(id, given.Name)
}

func (s spaces) wipe(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return nil, s.store.Wipe(id, time.Now())
}
