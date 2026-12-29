// Package mcptools lets an AI assistant work with the to-dos over MCP. It reads,
// adds and ticks, but cannot edit, archive or delete.
package mcptools

import (
	"context"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Miklakapi/slate/internal/store"
	"github.com/Miklakapi/slate/internal/version"
)

type tools struct {
	store   store.Store
	changed func()
}

// New serves the tools, and calls changed after every change. It does not check who asks.
func New(db store.Store, changed func()) http.Handler {
	t := tools{store: db, changed: changed}
	server := mcp.NewServer(&mcp.Implementation{Name: "slate", Version: version.VersionString()}, nil)
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	harmless := new(false)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "spaces",
		Description: "The spaces that hold the to-dos. Start here.",
		Annotations: readOnly,
	}, answer(t.spaces))

	mcp.AddTool(server, &mcp.Tool{
		Name: "todos",
		Description: "The unfinished to-dos with their subtasks, titles only. Read those marked (description) with todo. " +
			"The search finds a part of a word, so try its stem.",
		Annotations: readOnly,
	}, answer(t.todos))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "todo",
		Description: "Chosen to-dos in full, with their descriptions and subtasks, archived ones too.",
		Annotations: readOnly,
	}, answer(t.todo))

	mcp.AddTool(server, &mcp.Tool{
		Name: "archive",
		Description: "Old to-dos that were put away, titles only. Use it only when the user asks about the archive or about something old. " +
			"Read those marked (description) with todo. The search finds a part of a word, so try its stem.",
		Annotations: readOnly,
	}, answer(t.archive))

	mcp.AddTool(server, &mcp.Tool{
		Name: "add",
		Description: "Add a to-do to a space, or a subtask to a to-do. Only when the user asks. " +
			"A subtask reopens a finished parent. It cannot be edited or removed later, so get it right.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: harmless},
	}, answer(t.add))

	mcp.AddTool(server, &mcp.Tool{
		Name: "set_done",
		Description: "Tick or untick one to-do. Only when the user asks. " +
			"A to-do with unfinished subtasks cannot be ticked. Unticking a subtask unticks its parent.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: harmless, IdempotentHint: true},
	}, answer(t.setDone))

	// Every request stands alone, so there are no sessions to keep. The protection
	// against DNS rebinding would refuse a proxy on the same machine, and without
	// the token a rebound page gets nothing anyway.
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, DisableLocalhostProtection: true},
	)
}

// answer turns a function returning text into a tool. Plain text takes less room than JSON.
func answer[In any](tool func(In) (string, error)) mcp.ToolHandlerFor[In, any] {
	return func(_ context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		text, err := tool(in)
		if err != nil {
			return nil, nil, err
		}

		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	}
}
