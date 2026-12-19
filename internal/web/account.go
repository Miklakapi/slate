package web

import (
	"net/http"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/slate/internal/store"
)

// me tells the page who is logged in.
func (l login) me(w http.ResponseWriter, _ *http.Request, user store.User) {
	answer(w, map[string]any{
		"id":        user.ID,
		"username":  user.Username,
		"admin":     user.Admin(),
		"temporary": user.Temporary,
	}, nil)
}

func (l login) changePassword(w http.ResponseWriter, r *http.Request, user store.User) {
	given, err := decode[struct{ Password, NewPassword string }](r)
	if err != nil {
		answer(w, nil, err)
		return
	}

	// Not 401, the page would take it for an ended session and send the request again.
	check := func() (bool, error) { return weblogin.CheckPassword(user.PasswordHash, given.Password), nil }
	if !l.web.Verify(w, r, http.StatusForbidden, check) {
		return
	}

	if given.NewPassword == given.Password {
		answer(w, nil, invalid("the new password is the same"))
		return
	}
	hash, err := weblogin.HashPassword(given.NewPassword)
	if err != nil {
		answer(w, nil, err)
		return
	}
	if err := l.store.ChangePassword(user.ID, hash); err != nil {
		fail(w, "password not changed", err)
		return
	}

	// The new password has ended every session, this browser gets a new one.
	l.web.Start(w, r, sessionUserID(user))
}
