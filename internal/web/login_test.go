package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/config"
	"github.com/Miklakapi/slate/internal/store"
)

const (
	owner  = `{"username": "admin", "password": "correct horse"}`
	choice = `{"password": "correct horse"}`
)

func handler(t *testing.T) (http.Handler, store.Store) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "slate.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	h, err := New(config.Config{Login: weblogin.Config{LoginAttempts: 3, BlockFor: time.Hour}}, db)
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
	access, refresh := session(t, request(h, http.MethodPost, "/api/account", choice))
	return h, access, refresh
}

func refreshStatus(h http.Handler, cookies ...*http.Cookie) int {
	return request(h, http.MethodPost, "/api/refresh", "", cookies...).Code
}

func TestThePhoneGetsTheIconsBeforeTheLogin(t *testing.T) {
	h, _ := handler(t)

	for _, path := range []string{"/manifest.json", "/apple-touch-icon.png", "/icon-192.png", "/icon-512.png"} {
		if code := request(h, http.MethodGet, path, "").Code; code != 200 {
			t.Errorf("%s: %d", path, code)
		}
	}
}

func TestAdminIsSetUpOnce(t *testing.T) {
	h, _ := handler(t)

	if body := request(h, http.MethodGet, "/api/account", "").Body.String(); body != "{\"ready\":false}\n" {
		t.Errorf("before: %s", body)
	}
	if code := request(h, http.MethodPost, "/api/login", owner).Code; code != 401 {
		t.Errorf("a login before the setup: %d", code)
	}
	if code := request(h, http.MethodPost, "/api/account", `{"password": "short"}`).Code; code != 400 {
		t.Errorf("a short password: %d", code)
	}

	session(t, request(h, http.MethodPost, "/api/account", choice))

	if code := request(h, http.MethodPost, "/api/account", `{"password": "another one"}`).Code; code != 409 {
		t.Errorf("a second setup: %d", code)
	}
	session(t, request(h, http.MethodPost, "/api/login", owner))
}

func TestNewUserChangesThePasswordFirst(t *testing.T) {
	h, admin, _ := setUp(t)
	if code := request(h, http.MethodPost, "/api/users", guest, admin).Code; code != 200 {
		t.Fatalf("add: %d", code)
	}
	access, _ := session(t, request(h, http.MethodPost, "/api/login", guest))

	if code := request(h, http.MethodGet, "/api/spaces", "", access).Code; code != 403 {
		t.Errorf("data with a temporary password: %d", code)
	}
	same := `{"password": "temporary one", "newPassword": "temporary one"}`
	if code := request(h, http.MethodPut, "/api/account/password", same, access).Code; code != 400 {
		t.Errorf("keeping the temporary password: %d", code)
	}

	own := `{"password": "temporary one", "newPassword": "only mine now"}`
	fresh, _ := session(t, request(h, http.MethodPut, "/api/account/password", own, access))

	if code := request(h, http.MethodGet, "/api/spaces", "", fresh).Code; code != 200 {
		t.Errorf("data with an own password: %d", code)
	}
	if code := request(h, http.MethodPost, "/api/users", guest, fresh).Code; code != 403 {
		t.Errorf("a user who is not the admin adds a user: %d", code)
	}

	reset := `{"password": "temporary two"}`
	if code := request(h, http.MethodPut, "/api/users/2/password", reset, admin).Code; code != 204 {
		t.Fatalf("reset: %d", code)
	}
	if code := request(h, http.MethodGet, "/api/me", "", fresh).Code; code != 401 {
		t.Errorf("after a reset: %d", code)
	}
	fresh, _ = session(t, request(h, http.MethodPost, "/api/login", `{"username": "guest", "password": "temporary two"}`))

	if code := request(h, http.MethodDelete, "/api/users/2", "", admin).Code; code != 204 {
		t.Fatalf("archive: %d", code)
	}
	if code := request(h, http.MethodGet, "/api/me", "", fresh).Code; code != 401 {
		t.Errorf("an archived user: %d", code)
	}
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

func TestADeviceCanBeLoggedOut(t *testing.T) {
	h, access, _ := setUp(t)
	other, otherRefresh := session(t, request(h, http.MethodPost, "/api/login", owner))

	var devices []struct {
		ID      string
		Current bool
	}
	list := call(t, h, access, "GET", "/api/sessions", "", 200)
	if err := json.Unmarshal([]byte(list), &devices); err != nil || len(devices) != 2 {
		t.Fatalf("devices: %s", list)
	}
	for _, device := range devices {
		if !device.Current {
			call(t, h, access, "DELETE", "/api/sessions/"+device.ID, "", 204)
		}
	}

	call(t, h, other, "GET", "/api/me", "", 401)
	if code := refreshStatus(h, otherRefresh); code != 401 {
		t.Errorf("a refresh of the logged out device: %d", code)
	}
	call(t, h, access, "GET", "/api/me", "", 200)
}
