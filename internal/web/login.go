package web

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/store"
)

// How often an answer that lasts long asks whether its session is still there.
var sessionCheck = 30 * time.Second

type login struct {
	auth     weblogin.Auth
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

// untilLogout ends an answer that lasts long, such as a stream, when its session ends.
func (l login) untilLogout(next http.HandlerFunc) http.HandlerFunc {
	return l.web.Require(func(w http.ResponseWriter, r *http.Request, session weblogin.Session) {
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		go l.cancelWithSession(ctx, cancel, session, sessionCheck)

		next(w, r.WithContext(ctx))
	})
}

func (l login) cancelWithSession(ctx context.Context, cancel context.CancelFunc, session weblogin.Session, every time.Duration) {
	check := time.NewTicker(every)
	defer check.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-check.C:
			// Ended also when it cannot be told, the page then asks to be let in again.
			if active, err := l.auth.Active(ctx, session); !active {
				if err != nil && ctx.Err() == nil {
					slog.Error("session not checked", "error", err)
				}
				cancel()
				return
			}
		}
	}
}

func fail(w http.ResponseWriter, message string, err error) {
	slog.Error(message, "error", err)
	http.Error(w, message, http.StatusInternalServerError)
}
