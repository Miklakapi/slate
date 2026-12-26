// Package web serves the page with the to-dos.
package web

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/Miklakapi/weblogin"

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
	sessions, err := weblogin.NewSQLite(db.DB())
	if err != nil {
		return nil, err
	}
	proxies, err := weblogin.ParseProxies(cfg.Login.TrustedProxies)
	if err != nil {
		return nil, err
	}
	a := accounts{db}
	auth := weblogin.New(sessions, a, weblogin.Lifetimes{})
	lib, err := weblogin.NewWeb("slate", auth, cfg.Login)
	if err != nil {
		return nil, err
	}
	l := login{auth: auth, store: db, accounts: a, web: lib}

	// The directory is embedded, so it cannot be missing.
	files, _ := fs.Sub(static, "static")

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	lib.Routes(mux)
	lib.DeviceRoutes(mux)
	lib.TOTPRoutes(mux)
	lib.SetUpRoutes(mux, a)
	mux.HandleFunc("GET /api/me", l.requireSession(l.me))
	mux.HandleFunc("PUT /api/account/password", l.requireSession(l.changePassword))
	e := newEvents()
	routes(mux, db, l, e)

	tools := bearer(db, weblogin.NewGuard(cfg.Login.LoginAttempts, cfg.Login.BlockFor), proxies, mcptools.New(db, e.announce))
	mux.Handle("POST /mcp", tools)
	mux.Handle("GET /mcp", tools)

	// Other pages cannot make the browser post here.
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

// routes are what a user with a password of their own can do.
func routes(mux *http.ServeMux, db store.Store, l login, e *events) {
	s, t, u, m := spaces{db}, todos{db}, users{db, l.auth}, mcpTokens{db}

	mux.HandleFunc("GET /api/events", l.untilLogout(l.require(e.stream)))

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

	mux.HandleFunc("GET /api/users", l.requireAdmin(read(u.list)))
	mux.HandleFunc("POST /api/users", l.requireAdmin(e.change(u.add)))
	mux.HandleFunc("PUT /api/users/{id}/password", l.requireAdmin(e.change(u.resetPassword)))
	mux.HandleFunc("DELETE /api/users/{id}", l.requireAdmin(e.change(u.archive)))
	mux.HandleFunc("DELETE /api/users/{id}/totp", l.requireAdmin(e.change(u.disableTOTP)))
	mux.HandleFunc("POST /api/users/{id}/restore", l.requireAdmin(e.change(u.restore)))
}

// The page loads nothing from elsewhere, the QR code comes within the answer, and
// it is not meant to be framed.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}
