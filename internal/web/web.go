// Package web serves the page with the to-dos.
package web

import (
	"crypto/rand"
	"embed"
	"io/fs"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/Miklakapi/slate/internal/config"
	"github.com/Miklakapi/slate/internal/store"
)

//go:embed static
var static embed.FS

// New serves the files of the page to everybody, the data needs a login.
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
	mux.HandleFunc("GET /api/users", l.require(l.users))
	mux.HandleFunc("POST /api/users", l.requireAdmin(l.addUser))
	mux.HandleFunc("PUT /api/users/{id}/password", l.requireAdmin(l.resetPassword))
	mux.HandleFunc("DELETE /api/users/{id}", l.requireAdmin(l.archiveUser))
	mux.HandleFunc("POST /api/users/{id}/restore", l.requireAdmin(l.restoreUser))
	mux.HandleFunc("POST /api/login", l.logIn)
	mux.HandleFunc("POST /api/refresh", l.refresh)
	mux.HandleFunc("POST /api/logout", l.logOut)

	// Other pages cannot make the browser post here.
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

// The page loads nothing from elsewhere and is not meant to be framed.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
