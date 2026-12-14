package mcptools

import (
	"errors"
	"fmt"

	"github.com/Miklakapi/slate/internal/store"
)

type addInput struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Space       string `json:"space,omitempty" jsonschema:"name of the space, for a new to-do"`
	Parent      int64  `json:"parent,omitempty" jsonschema:"number of the to-do, for a new subtask"`
}

type setDoneInput struct {
	ID   int64 `json:"id" jsonschema:"number of the to-do, without #"`
	Done bool  `json:"done"`
}

func (t tools) add(in addInput) (string, error) {
	todo := store.Todo{ParentID: in.Parent, Title: in.Title, Description: in.Description}
	if in.Parent == 0 {
		space, err := t.space(in.Space)
		if err != nil {
			return "", err
		}
		todo.SpaceID = space.ID
	}

	id, err := t.store.AddTodo(todo)
	if err != nil {
		return "", explain(err, in.Parent)
	}

	t.changed()
	return fmt.Sprintf("Added #%d.", id), nil
}

func (t tools) setDone(in setDoneInput) (string, error) {
	set, state := t.store.Finish, "done"
	if !in.Done {
		set, state = func(id int64) error { return t.store.SetDone(id, false) }, "not done"
	}

	if err := set(in.ID); err != nil {
		return "", explain(err, in.ID)
	}

	t.changed()
	return fmt.Sprintf("#%d is %s.", in.ID, state), nil
}

// explain says which to-do was not found.
func explain(err error, id int64) error {
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("there is no to-do #%d, or it is in the archive", id)
	}
	return err
}
