package web

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/slate/internal/config"
	"github.com/Miklakapi/slate/internal/store"
)

const owner = `{"username": "admin", "password": "correct horse"}`

func handler(t *testing.T) (http.Handler, store.Store) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "slate.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	h, err := New(config.Config{LoginAttempts: 3, BlockFor: time.Hour}, db)
	if err != nil {
		t.Fatal(err)
	}
	return h, db
}

func request(h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}

	response := httptest.NewRecorder()
	h.ServeHTTP(response, r)
	return response
}

// session returns the access and refresh cookies of a successful answer.
func session(t *testing.T, response *httptest.ResponseRecorder) (*http.Cookie, *http.Cookie) {
	t.Helper()
	if response.Code != http.StatusNoContent {
		t.Fatalf("no session: %d %s", response.Code, response.Body)
	}
	cookies := response.Result().Cookies()
	return cookies[0], cookies[1]
}

func setUp(t *testing.T) (http.Handler, *http.Cookie, *http.Cookie) {
	t.Helper()
	h, _ := handler(t)
	access, refresh := session(t, request(h, http.MethodPost, "/api/account", owner))
	return h, access, refresh
}

func refreshStatus(h http.Handler, cookies ...*http.Cookie) int {
	return request(h, http.MethodPost, "/api/refresh", "", cookies...).Code
}

func TestAccountIsCreatedOnce(t *testing.T) {
	h, _ := handler(t)

	if body := request(h, http.MethodGet, "/api/account", "").Body.String(); body != "{\"exists\":false}\n" {
		t.Errorf("before: %s", body)
	}
	if code := request(h, http.MethodPost, "/api/account", `{"username": "admin", "password": "short"}`).Code; code != 400 {
		t.Errorf("a short password: %d", code)
	}

	session(t, request(h, http.MethodPost, "/api/account", owner))

	if code := request(h, http.MethodPost, "/api/account", `{"username": "x", "password": "another one"}`).Code; code != 409 {
		t.Errorf("a second account: %d", code)
	}
	session(t, request(h, http.MethodPost, "/api/login", owner))
}

func TestCookies(t *testing.T) {
	_, access, refresh := setUp(t)

	for _, cookie := range []*http.Cookie{access, refresh} {
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Secure {
			t.Errorf("cookie over HTTP = %+v", cookie)
		}
	}
}

func TestPasswordChangeEndsOldSessions(t *testing.T) {
	h, access, refresh := setUp(t)
	const change = `{"password": "correct horse", "newPassword": "battery staple"}`

	posing := &http.Cookie{Name: access.Name, Value: refresh.Value}
	for _, cookie := range []*http.Cookie{posing, {Name: access.Name, Value: access.Value + "x"}} {
		if code := request(h, http.MethodPut, "/api/account/password", change, cookie).Code; code != 401 {
			t.Errorf("without a valid access token: %d", code)
		}
	}

	wrong := `{"password": "wrong password", "newPassword": "battery staple"}`
	if code := request(h, http.MethodPut, "/api/account/password", wrong, access).Code; code != 403 {
		t.Errorf("a wrong current password: %d", code)
	}

	fresh, _ := session(t, request(h, http.MethodPut, "/api/account/password", change, access))

	if code := request(h, http.MethodPut, "/api/account/password", change, access).Code; code != 401 || fresh.Value == access.Value {
		t.Errorf("an old access token: %d", code)
	}
	if code := request(h, http.MethodPost, "/api/login", owner).Code; code != 401 {
		t.Errorf("the old password: %d", code)
	}
}

func TestRefreshTokenWorksOnce(t *testing.T) {
	h, _, refresh := setUp(t)

	_, fresh := session(t, request(h, http.MethodPost, "/api/refresh", "", refresh))

	if refreshStatus(h, refresh) != 401 {
		t.Error("a used refresh token works again")
	}
	if refreshStatus(h, fresh) != 204 {
		t.Error("the new refresh token does not work")
	}
}

func TestLogoutEndsRefreshToken(t *testing.T) {
	h, _, refresh := setUp(t)

	request(h, http.MethodPost, "/api/logout", "", refresh)

	if refreshStatus(h, refresh) != 401 {
		t.Error("a logged out refresh token works")
	}
}

func TestBlockedLogin(t *testing.T) {
	h, _, _ := setUp(t)
	code := func(password string) int {
		return request(h, http.MethodPost, "/api/login", `{"username": "admin", "password": "`+password+`"}`).Code
	}

	for _, want := range []int{401, 401, 429, 429} {
		if got := code("wrong"); got != want {
			t.Errorf("wrong password: %d, want %d", got, want)
		}
	}
	if got := code("correct horse"); got != 429 {
		t.Errorf("right password while blocked: %d", got)
	}
}
