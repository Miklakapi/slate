package web

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/slate/internal/store"
)

// call makes a logged in request and checks its status.
func call(t *testing.T, h http.Handler, access *http.Cookie, method, path, body string, status int) string {
	t.Helper()
	response := request(h, method, path, body, access)
	if response.Code != status {
		t.Fatalf("%s %s %s: %d %s", method, path, body, response.Code, response.Body)
	}
	return response.Body.String()
}

func isReadme(todo store.Todo) bool {
	return todo.Title == "README"
}

func TestTodos(t *testing.T) {
	h, access, _ := setUp(t)

	call(t, h, access, "POST", "/api/spaces", `{"name": "Coding", "color": "#b6d7a8"}`, 200)
	call(t, h, access, "POST", "/api/todos", `{"spaceId": 1, "title": "Slate"}`, 200)
	call(t, h, access, "POST", "/api/todos", `{"parentId": 1, "title": "README"}`, 200)
	call(t, h, access, "PUT", "/api/todos/1/star", `{"starred": true}`, 204)
	call(t, h, access, "PUT", "/api/todos/2/star", `{"starred": true}`, 400)
	call(t, h, access, "PUT", "/api/todos/2/done", `{"done": true}`, 204)

	var dashboard struct{ Starred, Recent []store.Todo }
	if err := json.Unmarshal([]byte(call(t, h, access, "GET", "/api/dashboard", "", 200)), &dashboard); err != nil {
		t.Fatal(err)
	}
	if len(dashboard.Recent) != 2 || len(dashboard.Starred) != 1 {
		t.Fatalf("dashboard = %+v", dashboard)
	}
	if child := dashboard.Recent[slices.IndexFunc(dashboard.Recent, isReadme)]; child.ParentTitle != "Slate" || !child.Done {
		t.Errorf("recent child = %+v", child)
	}

	call(t, h, access, "POST", "/api/todos/1/archive", "", 204)
	if list := call(t, h, access, "GET", "/api/spaces/1/todos", "", 200); list != "[]\n" {
		t.Errorf("after the archive: %s", list)
	}
}

func TestRefusals(t *testing.T) {
	h, access, _ := setUp(t)
	call(t, h, access, "POST", "/api/spaces", `{"name": "Coding"}`, 200)

	for _, test := range []struct {
		method, path, body string
		status             int
	}{
		{"POST", "/api/spaces", `{"name": "coding"}`, 409},
		{"DELETE", "/api/spaces/1", `{"name": "Home"}`, 400},
		{"POST", "/api/todos", `{"spaceId": 9, "title": "Lost"}`, 404},
		{"POST", "/api/todos", `{"spaceId": 1, "title": " "}`, 400},
		{"POST", "/api/todos", `{`, 400},
		{"PUT", "/api/todos/x/done", `{"done": true}`, 400},
		{"DELETE", "/api/todos/9", "", 404},
		{"POST", "/api/todos", `{"title": "` + strings.Repeat("x", maxBody) + `"}`, 400},
	} {
		call(t, h, access, test.method, test.path, test.body, test.status)
	}

	if code := request(h, "GET", "/api/spaces", "").Code; code != 401 {
		t.Errorf("without a login: %d", code)
	}
}

func TestOpenPagesHearAboutChanges(t *testing.T) {
	h, access, _ := setUp(t)
	server := httptest.NewServer(h)
	defer server.Close()

	listen, err := http.NewRequestWithContext(t.Context(), "GET", server.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	listen.AddCookie(access)
	stream, err := server.Client().Do(listen)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()

	lines := make(chan string)
	go func() {
		for scanner := bufio.NewScanner(stream.Body); scanner.Scan(); {
			if line := scanner.Text(); line != "" {
				lines <- line
			}
		}
	}()
	next := func() string {
		select {
		case line := <-lines:
			return line
		case <-time.After(5 * time.Second):
			t.Fatal("nothing heard")
			return ""
		}
	}

	if line := next(); line != ": listening" {
		t.Fatalf("first line = %q", line)
	}
	call(t, h, access, "POST", "/api/spaces", `{"name": "Coding"}`, 200)
	if line := next(); line != "data: changed" {
		t.Errorf("after a change = %q", line)
	}
}
