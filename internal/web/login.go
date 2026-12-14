package web

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Miklakapi/slate/internal/store"
)

const retryDelay = time.Second

type login struct {
	store   store.Store
	tokens  tokens
	guard   *guard
	proxies []netip.Prefix
	decoy   []byte // The hash checked when there is none to check.
}

type credentials struct{ Username, Password string }

func (l login) logIn(w http.ResponseWriter, r *http.Request) {
	given, err := decode[credentials](r)
	if err != nil {
		answer(w, nil, err)
		return
	}

	user, err := l.store.UserByName(given.Username)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		fail(w, "not logged in", err)
		return
	}
	// Checked all the same, so the time does not tell who can log in.
	if len(user.PasswordHash) == 0 {
		user.PasswordHash = l.decoy
	}

	if l.verify(w, r, user, given.Password, http.StatusUnauthorized) {
		l.start(w, r, user)
	}
}

// verify checks the password behind the guard, and answers itself when it does not let through.
func (l login) verify(w http.ResponseWriter, r *http.Request, user store.User, password string, wrong int) bool {
	address := clientAddress(r, l.proxies)

	ok, blocked := l.guard.try(address, time.Now(), func() bool {
		return bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)) == nil && user.ID != 0
	})
	if blocked > 0 {
		http.Error(w, fmt.Sprintf("too many failed logins, try again in %.0f minutes", math.Ceil(blocked.Minutes())), http.StatusTooManyRequests)
		return false
	}
	if !ok {
		slog.Info("failed login", "address", address)
		http.Error(w, "wrong username or password", wrong)
	}

	return ok
}

// refresh trades the refresh token for a new pair.
func (l login) refresh(w http.ResponseWriter, r *http.Request) {
	user, ok, err := l.takeRefreshToken(r)
	if err != nil {
		fail(w, "tokens not refreshed", err)
		return
	}
	if !ok {
		http.Error(w, "login required", http.StatusUnauthorized)
		return
	}

	l.start(w, r, user)
}

func (l login) logOut(w http.ResponseWriter, r *http.Request) {
	if _, _, err := l.takeRefreshToken(r); err != nil {
		fail(w, "not logged out", err)
		return
	}

	http.SetCookie(w, cookie(r, accessToken, "", -1))
	http.SetCookie(w, cookie(r, refreshToken, "", -1))
	w.WriteHeader(http.StatusNoContent)
}

// userHandler answers a request of somebody who is logged in.
type userHandler func(http.ResponseWriter, *http.Request, store.User)

// requireSession lets in who is logged in, also with a temporary password.
func (l login) requireSession(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, _, ok := l.tokens.read(r, accessToken)
		if !ok {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}

		next(w, r, user)
	}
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

// start gives the browser both tokens.
func (l login) start(w http.ResponseWriter, r *http.Request, user store.User) {
	now := time.Now()

	access, _, err := l.tokens.issue(accessToken, user, now)
	if err != nil {
		fail(w, "not logged in", err)
		return
	}
	refresh, id, err := l.tokens.issue(refreshToken, user, now)
	if err != nil {
		fail(w, "not logged in", err)
		return
	}
	if err := l.store.AddToken(id, now.Add(refreshToken.lasts), now); err != nil {
		fail(w, "not logged in", err)
		return
	}

	http.SetCookie(w, cookie(r, accessToken, access, int(accessToken.lasts.Seconds())))
	http.SetCookie(w, cookie(r, refreshToken, refresh, int(refreshToken.lasts.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

// takeRefreshToken is true for a valid token that has not been used or logged out.
func (l login) takeRefreshToken(r *http.Request) (store.User, bool, error) {
	user, id, ok := l.tokens.read(r, refreshToken)
	if !ok {
		return user, false, nil
	}

	ok, err := l.store.TakeToken(id)
	return user, ok, err
}

// The page also works over plain HTTP, when the proxy is down, so cookies are
// marked secure only when the browser came over HTTPS.
func cookie(r *http.Request, kind tokenKind, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     kind.cookie,
		Value:    value,
		Path:     kind.path,
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	}
}

func fail(w http.ResponseWriter, message string, err error) {
	slog.Error(message, "error", err)
	http.Error(w, message, http.StatusInternalServerError)
}
