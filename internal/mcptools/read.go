package mcptools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Miklakapi/slate/internal/store"
)

type spacesInput struct{}

type todosInput struct {
	Space string `json:"space" jsonschema:"name of the space"`
}

type todoInput struct {
	IDs []int64 `json:"ids" jsonschema:"numbers of the to-dos, without #"`
}

type archiveInput struct {
	Search string `json:"search,omitempty" jsonschema:"text in titles and descriptions"`
	Space  string `json:"space,omitempty" jsonschema:"name of a space, all of them by default"`
	Page   int    `json:"page,omitempty" jsonschema:"from 1, the newest first"`
}

func (t tools) spaces(spacesInput) (string, error) {
	spaces, err := t.store.Spaces()
	if err != nil || len(spaces) == 0 {
		return "There are no spaces yet. The user makes them in Slate.", err
	}

	var names []string
	for _, space := range spaces {
		names = append(names, space.Name)
	}

	return strings.Join(names, "\n"), nil
}

func (t tools) todos(in todosInput) (string, error) {
	space, err := t.space(in.Space)
	if err != nil {
		return "", err
	}
	// Stars are not shown, so it does not matter whose to ask for.
	todos, err := t.store.Todos(0, space.ID)
	if err != nil || len(todos) == 0 {
		return "No to-dos in " + space.Name + ".", err
	}

	var text strings.Builder
	for _, todo := range todos {
		if todo.ParentID == 0 {
			writeTree(&text, todo, todos, "")
		}
	}

	return text.String(), nil
}

func (t tools) todo(in todoInput) (string, error) {
	todos, err := t.store.Picked(0, in.IDs)
	if err != nil {
		return "", err
	}
	spaces, err := t.store.Spaces()
	if err != nil {
		return "", err
	}

	var text strings.Builder
	for _, todo := range todos {
		if belongsTo(todo, todos) {
			continue
		}

		where := placeOf(todo, spaces)
		if !todo.Archived.IsZero() {
			where += ", in the archive"
		}
		writeTree(&text, todo, todos, " ("+where+")")
	}
	for _, id := range in.IDs {
		if !slices.ContainsFunc(todos, func(todo store.Todo) bool { return todo.ID == id }) {
			fmt.Fprintf(&text, "There is no to-do #%d.\n", id)
		}
	}

	return text.String(), nil
}

func (t tools) archive(in archiveInput) (string, error) {
	filter := store.Filter{Search: in.Search, Page: in.Page}
	if in.Space != "" {
		space, err := t.space(in.Space)
		if err != nil {
			return "", err
		}
		filter.SpaceID = space.ID
	}

	archive, err := t.store.Archived(0, filter)
	if err != nil || len(archive.Todos) == 0 {
		return "Nothing found in the archive.", err
	}
	spaces, err := t.store.Spaces()
	if err != nil {
		return "", err
	}

	var text strings.Builder
	fmt.Fprintf(&text, "Page %d of %d.\n", archive.Page, archive.Pages)
	for _, todo := range archive.Todos {
		if belongsTo(todo, archive.Todos) {
			continue
		}

		writeTree(&text, todo, archive.Todos, " ("+placeOf(todo, spaces)+")")
	}

	return text.String(), nil
}

// space finds a space by its name, in any case of letters.
func (t tools) space(name string) (store.Space, error) {
	spaces, err := t.store.Spaces()
	if err != nil {
		return store.Space{}, err
	}

	i := slices.IndexFunc(spaces, func(s store.Space) bool { return strings.EqualFold(s.Name, name) })
	if i < 0 {
		return store.Space{}, fmt.Errorf("there is no space %q, see spaces", name)
	}

	return spaces[i], nil
}

// placeOf names the space of a to-do, and the parent of a subtask.
func placeOf(todo store.Todo, spaces []store.Space) string {
	place := spaces[slices.IndexFunc(spaces, func(s store.Space) bool { return s.ID == todo.SpaceID })].Name
	if todo.ParentID != 0 {
		place += ", subtask of " + todo.ParentTitle
	}

	return place
}

// belongsTo tells whether the parent of a to-do is in the list, so it is written under it.
func belongsTo(todo store.Todo, list []store.Todo) bool {
	return slices.ContainsFunc(list, func(parent store.Todo) bool { return parent.ID == todo.ParentID })
}

// writeTree writes a to-do with those of the list that are its subtasks.
func writeTree(text *strings.Builder, todo store.Todo, list []store.Todo, note string) {
	writeTodo(text, todo, "", note)
	for _, child := range list {
		if child.ParentID == todo.ID {
			writeTodo(text, child, "  ", "")
		}
	}
}

// Every line of a description is indented, so it cannot pose as a to-do.
func writeTodo(text *strings.Builder, todo store.Todo, indent, note string) {
	box := "[ ]"
	if todo.Done {
		box = "[x]"
	}
	fmt.Fprintf(text, "%s#%d %s %s%s\n", indent, todo.ID, box, todo.Title, note)

	if todo.Description != "" {
		for line := range strings.Lines(todo.Description) {
			fmt.Fprintf(text, "%s    %s\n", indent, strings.TrimRight(line, "\r\n"))
		}
	}
}
