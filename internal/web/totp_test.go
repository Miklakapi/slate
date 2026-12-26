package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

const guest = `{"username": "guest", "password": "temporary one"}`

// enableTOTP turns the second step on the way the page does.
func enableTOTP(t *testing.T, h http.Handler, access *http.Cookie, credentials string) {
	t.Helper()

	var given struct{ Secret string }
	if err := json.Unmarshal([]byte(call(t, h, access, "POST", "/api/totp", credentials, 200)), &given); err != nil {
		t.Fatal(err)
	}
	code, err := totp.GenerateCode(given.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	call(t, h, access, "POST", "/api/totp/enable", `{"code": "`+code+`"}`, 204)
}

func TestArchivingTurnsTheSecondStepOff(t *testing.T) {
	h, admin, _ := setUp(t)
	call(t, h, admin, "POST", "/api/users", guest, 200)
	access, _ := session(t, request(h, http.MethodPost, "/api/login", guest))

	enableTOTP(t, h, access, guest)
	if code := request(h, http.MethodPost, "/api/login", guest).Code; code != 401 {
		t.Errorf("a login without the code: %d", code)
	}

	call(t, h, admin, "DELETE", "/api/users/2", "", 204)
	call(t, h, admin, "POST", "/api/users/2/restore", `{"password": "temporary one"}`, 204)

	session(t, request(h, http.MethodPost, "/api/login", guest))
}

func TestAdminTurnsTheSecondStepOfAUserOff(t *testing.T) {
	h, admin, _ := setUp(t)
	call(t, h, admin, "POST", "/api/users", guest, 200)
	access, _ := session(t, request(h, http.MethodPost, "/api/login", guest))
	own := `{"password": "temporary one", "newPassword": "only mine now"}`
	access, _ = session(t, request(h, http.MethodPut, "/api/account/password", own, access))

	enableTOTP(t, h, access, `{"username": "guest", "password": "only mine now"}`)
	if list := call(t, h, admin, "GET", "/api/users", "", 200); !strings.Contains(list, `"username":"guest","archived":false,"totp":true`) {
		t.Errorf("users: %s", list)
	}
	call(t, h, access, "DELETE", "/api/users/2/totp", "", 403)
	call(t, h, admin, "DELETE", "/api/users/1/totp", "", 404)

	call(t, h, admin, "DELETE", "/api/users/2/totp", "", 204)

	session(t, request(h, http.MethodPost, "/api/login", `{"username": "guest", "password": "only mine now"}`))
}
