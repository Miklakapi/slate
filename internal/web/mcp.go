package web

import (
	"crypto/rand"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/Miklakapi/slate/internal/store"
)

type mcpTokens struct{ store store.Store }

func (m mcpTokens) list(_ *http.Request, user store.User) (any, error) {
	return m.store.MCPTokens(user.ID)
}

// create answers with the token, the only time it can be seen.
func (m mcpTokens) create(r *http.Request, user store.User) (any, error) {
	given, err := decode[struct{ Name string }](r)
	if err != nil {
		return nil, err
	}

	token := rand.Text()
	return map[string]string{"token": token}, m.store.AddMCPToken(user.ID, given.Name, hashToken(token))
}

func (m mcpTokens) remove(r *http.Request, user store.User) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}

	return nil, m.store.RemoveMCPToken(user.ID, id)
}

// The token is random and long, so a fast hash is enough.
func hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

// bearer lets in who sends a token of a user. Wrong ones count like wrong passwords,
// though apart from them, so a working assistant does not forgive mistakes on the login page.
func bearer(db store.Store, guard *guard, proxies []netip.Prefix, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given, sent := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !sent {
			http.Error(w, "token required", http.StatusUnauthorized)
			return
		}

		address := clientAddress(r, proxies)

		var err error
		ok, blocked := guard.try(address, time.Now(), func() bool {
			var known bool
			known, err = db.MCPTokenKnown(hashToken(given))
			return known
		})
		switch {
		case err != nil:
			fail(w, "token not checked", err)
		case blocked > 0:
			http.Error(w, "too many wrong tokens", http.StatusTooManyRequests)
		case !ok:
			slog.Info("wrong MCP token", "address", address)
			http.Error(w, "wrong token", http.StatusUnauthorized)
		default:
			next.ServeHTTP(w, r)
		}
	})
}
