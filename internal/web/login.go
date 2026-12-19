package web

import (
	"log/slog"
	"net/http"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/store"
)

type login struct {
	store    store.Store
	accounts accounts
	web      weblogin.Web
}

// userHandler answers a request of somebody who is logged in.
type userHandler func(http.ResponseWriter, *http.Request, store.User)

// requireSession lets in who is logged in, also with a temporary password.
func (l login) requireSession(next userHandler) http.HandlerFunc {
	return l.web.Require(func(w http.ResponseWriter, r *http.Request, session weblogin.Session) {
		user, err := l.accounts.user(session.UserID)
		if err != nil {
			fail(w, "user not read", err)
			return
		}

		next(w, r, user)
	})
}

// require lets in who is logged in with a password of their own.
func (l login) require(next userHandler) http.HandlerFunc {
	return l.requireSession(func(w http.ResponseWriter, r *http.Request, user store.User) {
		if user.Temporary {
			http.Error(w, "change your password first", http.StatusForbidden)
			return
		}

		next(w, r, user)
	})
}

func (l login) requireAdmin(next userHandler) http.HandlerFunc {
	return l.require(func(w http.ResponseWriter, r *http.Request, user store.User) {
		if !user.Admin() {
			http.Error(w, "only the admin can do this", http.StatusForbidden)
			return
		}

		next(w, r, user)
	})
}

func fail(w http.ResponseWriter, message string, err error) {
	slog.Error(message, "error", err)
	http.Error(w, message, http.StatusInternalServerError)
}
