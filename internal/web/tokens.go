package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Miklakapi/slate/internal/store"
)

type tokenKind struct {
	cookie string // Also the audience of the token, so one kind cannot pose as the other.
	path   string // Where the browser sends it.
	lasts  time.Duration
}

var (
	accessToken  = tokenKind{cookie: "slate_access", path: "/", lasts: 15 * time.Minute}
	refreshToken = tokenKind{cookie: "slate_refresh", path: "/api", lasts: 30 * 24 * time.Hour}
)

type tokens struct {
	secret []byte
	store  store.Store
}

// The key covers the login of the user, so a new password ends every token of theirs.
func (t tokens) key(user store.User) []byte {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(user.Username + "\x00"))
	mac.Write(user.PasswordHash)

	return mac.Sum(nil)
}

// issue returns a signed token and its ID.
func (t tokens) issue(kind tokenKind, user store.User, now time.Time) (string, string, error) {
	id := rand.Text()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        id,
		Subject:   strconv.FormatInt(user.ID, 10),
		Audience:  jwt.ClaimStrings{kind.cookie},
		ExpiresAt: jwt.NewNumericDate(now.Add(kind.lasts)),
	}).SignedString(t.key(user))

	return signed, id, err
}

// read returns the user and the ID of the token of this kind, when the request has a valid one.
func (t tokens) read(r *http.Request, kind tokenKind) (store.User, string, bool) {
	c, err := r.Cookie(kind.cookie)
	if err != nil {
		return store.User{}, "", false
	}

	var user store.User
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(c.Value, &claims, func(*jwt.Token) (any, error) {
		id, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			return nil, err
		}

		user, err = t.store.User(id)
		if err == nil && len(user.PasswordHash) == 0 {
			err = store.ErrNotFound
		}

		return t.key(user), err
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(kind.cookie),
		jwt.WithExpirationRequired())

	return user, claims.ID, err == nil
}
