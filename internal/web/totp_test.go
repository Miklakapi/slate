package web

import (
	"encoding/json"
	"net/http"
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
