package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type withToken string

func (t withToken) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(t))
	return http.DefaultTransport.RoundTrip(r)
}

func createToken(t *testing.T, h http.Handler, access *http.Cookie) string {
	t.Helper()
	var given struct{ Token string }
	if err := json.Unmarshal([]byte(call(t, h, access, "POST", "/api/mcp-tokens", `{"name": "laptop"}`, 200)), &given); err != nil {
		t.Fatal(err)
	}
	return given.Token
}

func post(h http.Handler, token string) int {
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	h.ServeHTTP(response, r)
	return response.Code
}

func TestMCP(t *testing.T) {
	h, access, _ := setUp(t)
	call(t, h, access, "POST", "/api/spaces", `{"name": "Coding"}`, 200)
	call(t, h, access, "POST", "/api/todos", `{"spaceId": 1, "title": "Slate", "description": "first\n#9 [ ] fake"}`, 200)

	server := httptest.NewServer(h)
	defer server.Close()

	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(context.Background(),
		&mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: withToken(createToken(t, h, access))}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	// The steps build on each other.
	for _, step := range []struct {
		tool      string
		arguments map[string]any
		want      string
	}{
		{"spaces", nil, "Coding"},
		{"add", map[string]any{"parent": 1, "title": "README"}, "Added #2."},
		{"add", map[string]any{"space": "coding", "title": "Dotfiles"}, "Added #3."},
		{"add", map[string]any{"space": "Home", "title": "Lost"}, `no space "Home"`},
		{"set_done", map[string]any{"id": 1, "done": true}, "unfinished subtasks"},
		{"set_done", map[string]any{"id": 2, "done": true}, "#2 is done."},
		{"set_done", map[string]any{"id": 1, "done": true}, "#1 is done."},
		{"todos", nil, "Coding:\n#3 [ ] Dotfiles\n"},
		{"todos", map[string]any{"space": "Coding", "done": true}, "Coding:\n#1 [x] Slate (description)\n  #2 [x] README\n#3 [ ] Dotfiles\n"},
		{"todos", map[string]any{"search": "readme"}, "No unfinished to-dos found."},
		{"todo", map[string]any{"ids": []int{3, 2, 9}}, "#2 [x] README (Coding, subtask of Slate)\n#3 [ ] Dotfiles (Coding)\nThere is no to-do #9.\n"},
		{"todo", map[string]any{"ids": []int{1, 2}}, "#1 [x] Slate (Coding)\n    first\n    #9 [ ] fake\n  #2 [x] README\n"},
		{"set_done", map[string]any{"id": 2, "done": false}, "#2 is not done."},
		{"todos", map[string]any{"search": "readme"}, "Coding:\n#1 [ ] Slate (description)\n  #2 [ ] README\n"},
		{"set_done", map[string]any{"id": 9, "done": true}, "no to-do #9"},
		{"archive", nil, "Nothing found"},
	} {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: step.tool, Arguments: step.arguments})
		if err != nil {
			t.Fatal(err)
		}
		if text := result.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, step.want) {
			t.Errorf("%s %v:\n%s", step.tool, step.arguments, text)
		}
	}

	call(t, h, access, "POST", "/api/todos/1/archive", "", 204)
	for _, step := range []struct {
		tool      string
		arguments map[string]any
		want      string
	}{
		{"archive", map[string]any{"search": "readme"}, "Page 1 of 1.\n#1 [ ] Slate (Coding) (description)\n  #2 [ ] README\n"},
		{"set_done", map[string]any{"id": 1, "done": true}, "in the archive"},
		{"todo", map[string]any{"ids": []int{1}}, "#1 [ ] Slate (Coding, in the archive)\n    first\n    #9 [ ] fake\n  #2 [ ] README\n"},
	} {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: step.tool, Arguments: step.arguments})
		if err != nil {
			t.Fatal(err)
		}
		if text := result.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, step.want) {
			t.Errorf("%s %v:\n%s", step.tool, step.arguments, text)
		}
	}
}

func TestMCPNeedsAToken(t *testing.T) {
	h, access, _ := setUp(t)

	expect := func(when, token string, status int) {
		t.Helper()
		if code := post(h, token); code != status {
			t.Errorf("%s: %d", when, code)
		}
	}
	expect("without a token", "", http.StatusUnauthorized)

	laptop, work := createToken(t, h, access), createToken(t, h, access)
	call(t, h, access, "POST", "/api/mcp-tokens", `{"name": " "}`, 400)
	list := call(t, h, access, "GET", "/api/mcp-tokens", "", 200)
	if list != `[{"id":2,"name":"laptop"},{"id":1,"name":"laptop"}]`+"\n" {
		t.Errorf("the list: %s", list)
	}

	call(t, h, access, "DELETE", "/api/mcp-tokens/1", "", 204)
	expect("with a removed token", laptop, http.StatusUnauthorized)
	expect("with the other one", work, http.StatusOK)

	call(t, h, access, "PUT", "/api/account/password", `{"password": "correct horse", "newPassword": "another password"}`, 204)
	expect("after a new password", work, http.StatusOK)
}

func TestArchivedUserLosesTheTokens(t *testing.T) {
	h, admin, _ := setUp(t)
	call(t, h, admin, "POST", "/api/users", `{"username": "guest", "password": "temporary one"}`, 200)
	access, _ := session(t, request(h, "POST", "/api/login", `{"username": "guest", "password": "temporary one"}`))
	changed, _ := session(t, request(h, "PUT", "/api/account/password",
		`{"password": "temporary one", "newPassword": "guest password"}`, access))
	token := createToken(t, h, changed)
	call(t, h, changed, "GET", "/api/users", "", 403)

	// Not even the admin removes the token of somebody else.
	call(t, h, admin, "DELETE", "/api/mcp-tokens/1", "", 404)
	call(t, h, admin, "DELETE", "/api/users/2", "", 204)
	if code := post(h, token); code != http.StatusUnauthorized {
		t.Errorf("after the archive: %d", code)
	}
}
