package apitest

import (
	"net/http"
	"regexp"
	"testing"
)

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func TestLogin(t *testing.T) {
	t.Parallel()

	t.Run("valid credentials return a session", func(t *testing.T) {
		t.Parallel()
		s, err := api().Login(ctx(t), alex, password)
		if err != nil {
			t.Fatal(err)
		}
		if !uuidRE.MatchString(s.Token) {
			t.Errorf("token %q is not a UUID", s.Token)
		}
		if s.User.Email != alex || s.User.Name == "" {
			t.Errorf("unexpected user %+v", s.User)
		}
	})

	t.Run("email is case-insensitive", func(t *testing.T) {
		t.Parallel()
		if _, err := api().Login(ctx(t), "ALEX@QuickCart.test", password); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("each login gets a fresh token", func(t *testing.T) {
		t.Parallel()
		a, err1 := api().Login(ctx(t), sam, password)
		b, err2 := api().Login(ctx(t), sam, password)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		if a.Token == b.Token {
			t.Error("two logins returned the same token")
		}
	})
}

func TestLoginRejectsBadInput(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		body   any
		status int
		code   string
	}{
		{"wrong password", map[string]string{"email": alex, "password": "nope"}, http.StatusUnauthorized, "invalid_credentials"},
		{"unknown user", map[string]string{"email": "ghost@quickcart.test", "password": password}, http.StatusUnauthorized, "invalid_credentials"},
		{"missing password", map[string]string{"email": alex}, http.StatusBadRequest, "invalid_body"},
		{"missing email", map[string]string{"password": password}, http.StatusBadRequest, "invalid_body"},
		{"email is a number", map[string]any{"email": 42, "password": password}, http.StatusBadRequest, "invalid_body"},
		{"malformed JSON", `{"email":`, http.StatusBadRequest, "invalid_body"},
		{"empty body", "", http.StatusBadRequest, "invalid_body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res, body, err := api().Do(ctx(t), http.MethodPost, "/api/login", tc.body)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d (body %s)", res.StatusCode, tc.status, body)
			}
			if !regexp.MustCompile(`"code":"` + tc.code + `"`).Match(body) {
				t.Errorf("body %s does not carry error code %q", body, tc.code)
			}
		})
	}
}
