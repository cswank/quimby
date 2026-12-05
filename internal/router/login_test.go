package router

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cswank/quimby/internal/schema"
	"golang.org/x/crypto/bcrypt"
)

type fakeUser struct {
	usr schema.User
	err error
}

func (f fakeUser) Get(username string) (schema.User, error) {
	return f.usr, f.err
}

func TestLoginFailuresRedirect(t *testing.T) {
	pw, err := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		user fakeUser
		form url.Values
	}{
		{"unknown user", fakeUser{err: fmt.Errorf("not found")}, url.Values{"username": {"bob"}, "password": {"right"}}},
		{"wrong password", fakeUser{usr: schema.User{Name: "bob", Password: pw}}, url.Values{"username": {"bob"}, "password": {"wrong"}}},
		{"unreadable two factor secret", fakeUser{usr: schema.User{Name: "bob", Password: pw, TFA: []byte("garbage")}}, url.Values{"username": {"bob"}, "password": {"right"}, "token": {"123456"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := server{user: tt.user}
			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tt.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()

			handle(s.doLogin)(w, req)

			if w.Code != http.StatusSeeOther {
				t.Fatalf("got status %d, want %d", w.Code, http.StatusSeeOther)
			}
			if loc := w.Header().Get("Location"); !strings.HasPrefix(loc, "/login?error=") {
				t.Fatalf("got redirect to %q, want /login?error=...", loc)
			}
		})
	}
}
