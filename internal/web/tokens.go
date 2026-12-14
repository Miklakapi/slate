package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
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

// The key covers the account, so a new password ends every token.
func (t tokens) key() ([]byte, error) {
	account, err := t.store.Account()
	if err != nil {
		return nil, err
	}

	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(account.Username + "\x00"))
	mac.Write(account.PasswordHash)

	return mac.Sum(nil), nil
}

// issue returns a signed token and its ID.
func (t tokens) issue(kind tokenKind, now time.Time) (string, string, error) {
	key, err := t.key()
	if err != nil {
		return "", "", err
	}

	id := rand.Text()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        id,
		Audience:  jwt.ClaimStrings{kind.cookie},
		ExpiresAt: jwt.NewNumericDate(now.Add(kind.lasts)),
	}).SignedString(key)

	return signed, id, err
}

// read returns the ID of the token of this kind, when the request has a valid one.
func (t tokens) read(r *http.Request, kind tokenKind) (string, bool) {
	c, err := r.Cookie(kind.cookie)
	if err != nil {
		return "", false
	}

	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(c.Value, &claims, func(*jwt.Token) (any, error) { return t.key() },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(kind.cookie),
		jwt.WithExpirationRequired())

	return claims.ID, err == nil
}
