package web

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Miklakapi/slate/internal/store"
)

// How many of the newest and of the last changed to-dos the dashboard shows.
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
	added, err := t.store.Added(user.ID, recentTodos)
	if err != nil {
		return nil, err
	}
	changed, err := t.store.Changed(user.ID, recentTodos)

	return map[string]any{"starred": starred, "added": added, "changed": changed}, err
}

func (t todos) archived(r *http.Request, user store.User) (any, error) {
	query := r.URL.Query()
	// Without a number there is no space to narrow to, and the page is the first one.
	space, _ := strconv.ParseInt(query.Get("space"), 10, 64)
	page, _ := strconv.Atoi(query.Get("page"))

	return t.store.Archived(user.ID, store.Filter{Search: query.Get("search"), SpaceID: space, Page: page})
}

func (t todos) show(r *http.Request, user store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return t.store.Todo(user.ID, id)
}

func (t todos) add(r *http.Request, _ store.User) (any, error) {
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
	})

	return created{id}, err
}

func (t todos) edit(r *http.Request, _ store.User) (any, error) {
	id, given, err := input[textFields](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.EditTodo(id, given.Title, given.Description, time.Now())
}

func (t todos) done(r *http.Request, _ store.User) (any, error) {
	id, given, err := input[struct{ Done bool }](r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.SetDone(id, given.Done)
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

func (t todos) archive(r *http.Request, _ store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return nil, t.store.Archive(id, time.Now())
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
