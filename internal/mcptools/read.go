package mcptools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Miklakapi/slate/internal/store"
)

type spacesInput struct{}

type todosInput struct {
	Space  string `json:"space,omitempty" jsonschema:"name of a space, all of them by default"`
	Search string `json:"search,omitempty" jsonschema:"text in titles and descriptions, of subtasks too"`
	Done   bool   `json:"done,omitempty" jsonschema:"the finished ones too"`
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
	query := store.Query{Search: in.Search, Done: in.Done}
	if in.Space != "" {
		space, err := t.space(in.Space)
		if err != nil {
			return "", err
		}
		query.SpaceID = space.ID
	}

	// Stars are not shown, so it does not matter whose to ask for.
	todos, err := t.store.Found(0, query)
	if err != nil || len(todos) == 0 {
		return nothingFound(in.Done), err
	}
	spaces, err := t.store.Spaces()
	if err != nil {
		return "", err
	}

	var text strings.Builder
	for _, space := range spaces {
		heading := space.Name + ":\n"
		for _, todo := range todos {
			if todo.SpaceID == space.ID && todo.ParentID == 0 {
				text.WriteString(heading)
				heading = ""
				writeTree(&text, todo, todos, "", writeShort)
			}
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
		writeTree(&text, todo, todos, " ("+where+")", writeFull)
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

		writeTree(&text, todo, archive.Todos, " ("+placeOf(todo, spaces)+")", writeShort)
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

func nothingFound(done bool) string {
	if done {
		return "No to-dos found."
	}
	return "No unfinished to-dos found."
}

// belongsTo tells whether the parent of a to-do is in the list, so it is written under it.
func belongsTo(todo store.Todo, list []store.Todo) bool {
	return slices.ContainsFunc(list, func(parent store.Todo) bool { return parent.ID == todo.ParentID })
}

type writer func(text *strings.Builder, todo store.Todo, indent, note string)

// writeTree writes a to-do with those of the list that are its subtasks.
func writeTree(text *strings.Builder, todo store.Todo, list []store.Todo, note string, write writer) {
	write(text, todo, "", note)
	for _, child := range list {
		if child.ParentID == todo.ID {
			write(text, child, "  ", "")
		}
	}
}

// writeShort writes the title, and tells that there is a description to read.
func writeShort(text *strings.Builder, todo store.Todo, indent, note string) {
	if todo.Description != "" {
		note += " (description)"
	}
	writeTitle(text, todo, indent, note)
}

// Every line of a description is indented, so it cannot pose as a to-do.
func writeFull(text *strings.Builder, todo store.Todo, indent, note string) {
	writeTitle(text, todo, indent, note)

	if todo.Description != "" {
		for line := range strings.Lines(todo.Description) {
			fmt.Fprintf(text, "%s    %s\n", indent, strings.TrimRight(line, "\r\n"))
		}
	}
}

func writeTitle(text *strings.Builder, todo store.Todo, indent, note string) {
	box := "[ ]"
	if todo.Done {
		box = "[x]"
	}
	fmt.Fprintf(text, "%s#%d %s %s%s\n", indent, todo.ID, box, todo.Title, note)
}
