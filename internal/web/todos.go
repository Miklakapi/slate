package web

import (
	"net/http"

	"github.com/Miklakapi/slate/internal/store"
)

// How many of the last changed to-dos the dashboard shows.
const recentTodos = 10

type todos struct{ store store.Store }

type textFields struct{ Title, Description string }

type placeFields struct{ SpaceID, ParentID int64 }

func (t todos) inSpace(r *http.Request, user store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return t.store.Todos(user.ID, id)
}

func (t todos) dashboard(_ *http.Request, user store.User) (any, error) {
	starred, err := t.store.Starred(user.ID)
	if err != nil {
		return nil, err
	}
	recent, err := t.store.Recent(user.ID, recentTodos)

	return map[string]any{"starred": starred, "recent": recent}, err
}

func (t todos) archived(_ *http.Request, user store.User) (any, error) {
	return t.store.Archived(user.ID)
}

// show also marks the to-do as read.
func (t todos) show(r *http.Request, user store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return t.store.OpenTodo(id, stamp(user))
}

func (t todos) versions(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return t.store.Versions(id)
}

func (t todos) add(r *http.Request, user store.User) (any, error) {
	given, err := decode[struct {
		textFields
		placeFields
	}](r)
	if err != nil {
		return nil, err
	}

	id, err := t.store.AddTodo(store.Todo{
		SpaceID:     given.SpaceID,
		ParentID:    given.ParentID,
		Title:       given.Title,
		Description: given.Description,
	}, stamp(user))

	return created{id}, err
}

func (t todos) edit(r *http.Request, user store.User) (any, error) {
	id, given, err := input[textFields](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.EditTodo(id, given.Title, given.Description, stamp(user))
}

func (t todos) done(r *http.Request, user store.User) (any, error) {
	id, given, err := input[struct{ Done bool }](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.SetDone(id, given.Done, stamp(user))
}

func (t todos) star(r *http.Request, user store.User) (any, error) {
	id, given, err := input[struct{ Starred bool }](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.SetStarred(user.ID, id, given.Starred)
}

func (t todos) move(r *http.Request, _ store.User) (any, error) {
	id, given, err := input[placeFields](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.MoveTodo(id, given.SpaceID, given.ParentID)
}

func (t todos) reorder(r *http.Request, _ store.User) (any, error) {
	given, err := decode[struct{ IDs []int64 }](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.ReorderTodos(given.IDs)
}

func (t todos) archive(r *http.Request, user store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.Archive(id, stamp(user))
}

func (t todos) restore(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.Restore(id)
}

func (t todos) remove(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.DeleteTodo(id)
}
