package auth

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/laposa/onyx/app-go/internal/model"
)

func md5hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

type fakeStore struct {
	customers []model.Customer
	boUsers   map[int]bool
	pgUser    string
	pgPass    string
	err       error
}

func (f *fakeStore) find(match func(model.Customer) bool) ([]model.Customer, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []model.Customer
	for i := len(f.customers) - 1; i >= 0; i-- { // newest first
		if match(f.customers[i]) {
			out = append(out, f.customers[i])
		}
	}
	return out, nil
}

func (f *fakeStore) CustomersByEmail(_ context.Context, email string) ([]model.Customer, error) {
	return f.find(func(c model.Customer) bool { return strings.EqualFold(c.Email, email) })
}

func (f *fakeStore) CustomersByUsername(_ context.Context, u string) ([]model.Customer, error) {
	return f.find(func(c model.Customer) bool { return strings.EqualFold(c.Username, u) })
}

func (f *fakeStore) IsBackofficeUser(_ context.Context, id int) (bool, error) {
	return f.boUsers[id], nil
}

func (f *fakeStore) CheckCredentials(_ context.Context, u, p string) bool {
	return u == f.pgUser && p == f.pgPass
}

func newAuth(store *fakeStore) *Authenticator {
	return &Authenticator{Store: store, Type: TypePostgreSQL, Host: "db.local"}
}

func TestAuthenticateCustomer(t *testing.T) {
	store := &fakeStore{
		customers: []model.Customer{
			{ID: 1, Email: "editor@example.com", Password: md5hex("secret"), Status: 1, FirstName: "Ed", LastName: "Itor"},
			{ID: 2, Email: "shopper@example.com", Password: md5hex("secret"), Status: 1},
			{ID: 3, Email: "disabled@example.com", Password: md5hex("secret"), Status: 0},
			{ID: 4, Email: "UPPER@example.com", Password: strings.ToUpper(md5hex("secret")), Status: 2},
		},
		boUsers: map[int]bool{1: true, 3: true, 4: true},
	}
	a := newAuth(store)
	ctx := context.Background()

	u, err := a.Authenticate(ctx, "Editor@Example.com", "secret")
	if err != nil || u == nil || u.ID != 1 || u.Superuser || u.Name != "Ed Itor" {
		t.Fatalf("valid BO user: got %+v, %v", u, err)
	}
	cases := []struct{ name, user, pass string }{
		{"wrong password", "editor@example.com", "nope"},
		{"not a BO user", "shopper@example.com", "secret"},
		{"disabled", "disabled@example.com", "secret"},
		{"unknown", "nobody@example.com", "secret"},
		{"empty password", "editor@example.com", ""},
	}
	for _, c := range cases {
		if u, err := a.Authenticate(ctx, c.user, c.pass); u != nil || err != nil {
			t.Errorf("%s: got %+v, %v; want nil, nil", c.name, u, err)
		}
	}
	if u, _ := a.Authenticate(ctx, "upper@example.com", "secret"); u == nil {
		t.Error("upper-case stored hash should match")
	}

	store.err = errors.New("db down")
	if _, err := a.Authenticate(ctx, "editor@example.com", "secret"); err == nil {
		t.Error("store error should be returned")
	}
}

func TestAuthenticateUsernameLogin(t *testing.T) {
	store := &fakeStore{
		customers: []model.Customer{{ID: 9, Username: "ed@site", Email: "x@example.com", Password: md5hex("pw"), Status: 1}},
		boUsers:   map[int]bool{9: true},
	}
	a := newAuth(store)
	a.UsernameLogin = true
	// An email-shaped username is looked up by username when login_type is username.
	store.customers[0].Username = "ed@example.com"
	if u, _ := a.Authenticate(context.Background(), "ed@example.com", "pw"); u == nil || u.ID != 9 {
		t.Errorf("username login: got %+v", u)
	}
}

func TestPickCustomer(t *testing.T) {
	// Newest first. A single match is used whatever its status.
	if c := pickCustomer([]model.Customer{{ID: 1, Status: 4}}); c == nil || c.ID != 1 {
		t.Errorf("single: %+v", c)
	}
	list := []model.Customer{{ID: 3, Status: 5}, {ID: 2, Status: 4}, {ID: 1, Status: 1}}
	if c := pickCustomer(list); c == nil || c.ID != 1 {
		t.Errorf("multiple: %+v", c)
	}
	if c := pickCustomer([]model.Customer{{ID: 2, Status: 4}, {ID: 1, Status: 5}}); c != nil {
		t.Errorf("only deleted/guest: %+v", c)
	}
}

func TestAuthenticateSuperuser(t *testing.T) {
	a := newAuth(&fakeStore{pgUser: "pgadmin", pgPass: "pw"})
	u, err := a.Authenticate(context.Background(), "pgadmin", "pw")
	if err != nil || u == nil || !u.Superuser || u.ID != 0 || u.Email != "pgadmin@db.local" {
		t.Fatalf("got %+v, %v", u, err)
	}
	if u, _ := a.Authenticate(context.Background(), "pgadmin", "bad"); u != nil {
		t.Error("bad password accepted")
	}
}

func TestAuthenticateFlat(t *testing.T) {
	a := &Authenticator{Store: &fakeStore{}, Type: TypeFlat, FlatUsername: "admin", FlatPassword: "pw"}
	if u, _ := a.Authenticate(context.Background(), "admin", "pw"); u == nil || !u.Superuser {
		t.Errorf("flat login failed: %+v", u)
	}
	for _, c := range [][2]string{{"admin", "x"}, {"x", "pw"}} {
		if u, _ := a.Authenticate(context.Background(), c[0], c[1]); u != nil {
			t.Errorf("flat %v accepted", c)
		}
	}
	a.FlatUsername, a.FlatPassword = "", ""
	if u, _ := a.Authenticate(context.Background(), "", ""); u != nil {
		t.Error("empty flat credentials accepted")
	}
}

func TestSessions(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	s := &Sessions{Secret: []byte("0123456789abcdef0123456789abcdef"), CookieName: "c", TTL: time.Hour, now: func() time.Time { return now }}
	v, err := s.Encode(User{ID: 7, Username: "ed", Superuser: true})
	if err != nil {
		t.Fatal(err)
	}
	if u := s.Decode(v); u == nil || u.ID != 7 || !u.Superuser {
		t.Fatalf("decode: %+v", u)
	}

	data, sig, _ := strings.Cut(v, ".")
	tampered := strings.Replace(data, data[:4], "AAAA", 1) + "." + sig
	for name, bad := range map[string]string{
		"tampered":  tampered,
		"no sig":    data,
		"empty":     "",
		"other key": func() string { o := *s; o.Secret = []byte("x"); w, _ := o.Encode(User{ID: 7}); return w }(),
	} {
		if u := s.Decode(bad); u != nil {
			t.Errorf("%s accepted: %+v", name, u)
		}
	}

	now = now.Add(time.Hour)
	if u := s.Decode(v); u != nil {
		t.Error("expired session accepted")
	}
}

func TestIsEmail(t *testing.T) {
	for in, want := range map[string]bool{
		"a@b.com": true, "pgadmin": false, "Ed <a@b.com>": false, "a@": false,
	} {
		if got := isEmail(in); got != want {
			t.Errorf("isEmail(%q) = %v", in, got)
		}
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewLimiter(2, time.Minute)
	l.now = func() time.Time { return now }

	l.Fail("ip", "user")
	if !l.Allowed("ip", "user") {
		t.Fatal("blocked after 1 failure")
	}
	l.Fail("ip", "user")
	if l.Allowed("ip", "other") {
		t.Fatal("allowed after 2 failures for ip")
	}
	if !l.Allowed("ip2", "other") {
		t.Fatal("unrelated keys blocked")
	}
	l.Reset("ip")
	if l.Allowed("ip", "user") {
		t.Fatal("reset of ip should not clear user")
	}
	now = now.Add(time.Minute)
	if !l.Allowed("ip", "user") {
		t.Fatal("still blocked after window")
	}
}
