// Package web serves the page with the to-dos.
package web

import (
	"crypto/rand"
	"embed"
	"io/fs"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/Miklakapi/slate/internal/config"
	"github.com/Miklakapi/slate/internal/mcptools"
	"github.com/Miklakapi/slate/internal/store"
)

// No request needs more.
const maxBody = 1 << 16

//go:embed static
var static embed.FS

// New serves the files of the page to everybody, the data needs a login, or a token over MCP.
func New(cfg config.Config, db store.Store) (http.Handler, error) {
	secret, err := db.Secret()
	if err != nil {
		return nil, err
	}
	proxies, err := cfg.Proxies()
	if err != nil {
		return nil, err
	}
	decoy, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	l := login{store: db, tokens: tokens{secret: secret, store: db}, guard: newGuard(cfg), proxies: proxies, decoy: decoy}

	// The directory is embedded, so it cannot be missing.
	files, _ := fs.Sub(static, "static")

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /api/account", l.account)
	mux.HandleFunc("POST /api/account", l.setUp)
	mux.HandleFunc("GET /api/me", l.requireSession(l.me))
	mux.HandleFunc("PUT /api/account/password", l.requireSession(l.changePassword))
	mux.HandleFunc("POST /api/login", l.logIn)
	mux.HandleFunc("POST /api/refresh", l.refresh)
	mux.HandleFunc("POST /api/logout", l.logOut)
	e := newEvents()
	routes(mux, db, l, e)

	tools := bearer(db, newGuard(cfg), proxies, mcptools.New(db, e.announce))
	mux.Handle("POST /mcp", tools)
	mux.Handle("GET /mcp", tools)

	// Other pages cannot make the browser post here.
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

// routes are what a user with a password of their own can do.
func routes(mux *http.ServeMux, db store.Store, l login, e *events) {
	s, t, u, m := spaces{db}, todos{db}, users{db}, mcpTokens{db}

	mux.HandleFunc("GET /api/events", l.require(e.stream))

	mux.HandleFunc("GET /api/spaces", l.require(read(s.list)))
	mux.HandleFunc("POST /api/spaces", l.require(e.change(s.add)))
	mux.HandleFunc("PUT /api/spaces/order", l.require(e.change(s.reorder)))
	mux.HandleFunc("PUT /api/spaces/{id}", l.require(e.change(s.edit)))
	mux.HandleFunc("DELETE /api/spaces/{id}", l.require(e.change(s.remove)))
	mux.HandleFunc("POST /api/spaces/{id}/wipe", l.require(e.change(s.wipe)))
	mux.HandleFunc("GET /api/spaces/{id}/todos", l.require(read(t.inSpace)))

	mux.HandleFunc("GET /api/dashboard", l.require(read(t.dashboard)))
	mux.HandleFunc("GET /api/archive", l.require(read(t.archived)))
	mux.HandleFunc("POST /api/todos", l.require(e.change(t.add)))
	mux.HandleFunc("PUT /api/todos/order", l.require(e.change(t.reorder)))
	mux.HandleFunc("GET /api/todos/{id}", l.require(read(t.show)))
	mux.HandleFunc("PUT /api/todos/{id}", l.require(e.change(t.edit)))
	mux.HandleFunc("DELETE /api/todos/{id}", l.require(e.change(t.remove)))
	mux.HandleFunc("PUT /api/todos/{id}/done", l.require(e.change(t.done)))
	mux.HandleFunc("PUT /api/todos/{id}/star", l.require(e.change(t.star)))
	mux.HandleFunc("PUT /api/todos/{id}/place", l.require(e.change(t.move)))
	mux.HandleFunc("POST /api/todos/{id}/archive", l.require(e.change(t.archive)))
	mux.HandleFunc("POST /api/todos/{id}/restore", l.require(e.change(t.restore)))

	mux.HandleFunc("GET /api/mcp-tokens", l.require(read(m.list)))
	mux.HandleFunc("POST /api/mcp-tokens", l.require(read(m.create)))
	mux.HandleFunc("DELETE /api/mcp-tokens/{id}", l.require(read(m.remove)))

	mux.HandleFunc("GET /api/users", l.require(read(u.list)))
	mux.HandleFunc("POST /api/users", l.requireAdmin(e.change(u.add)))
	mux.HandleFunc("PUT /api/users/{id}/password", l.requireAdmin(e.change(u.resetPassword)))
	mux.HandleFunc("DELETE /api/users/{id}", l.requireAdmin(e.change(u.archive)))
	mux.HandleFunc("POST /api/users/{id}/restore", l.requireAdmin(e.change(u.restore)))
}

// The page loads nothing from elsewhere and is not meant to be framed.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}
