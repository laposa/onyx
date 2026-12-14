// Package auth implements back office authentication compatible with
// lib/onyx.bo.authentication.php from the PHP version.
package auth

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"net/mail"
	"strings"

	"github.com/laposa/onyx/app-go/internal/model"
)

// User is an authenticated back office user.
type User struct {
	ID        int    `json:"id"` // 0 for superusers
	Username  string `json:"u"`
	Email     string `json:"e"`
	Name      string `json:"n,omitempty"`
	Superuser bool   `json:"su"`
}

// Store is the data access the authenticator needs.
type Store interface {
	CustomersByEmail(ctx context.Context, email string) ([]model.Customer, error)
	CustomersByUsername(ctx context.Context, username string) ([]model.Customer, error)
	IsBackofficeUser(ctx context.Context, customerID int) (bool, error)
	CheckCredentials(ctx context.Context, user, password string) bool
}

// Superuser authentication types (ONYX_AUTH_TYPE).
const (
	TypePostgreSQL = "postgresql"
	TypeFlat       = "flat"
)

// Authenticator checks credentials.
type Authenticator struct {
	Store Store
	// Type selects how non-email usernames (superusers) are checked.
	Type string
	// FlatUsername/FlatPassword are used when Type is TypeFlat.
	FlatUsername, FlatPassword string
	// UsernameLogin mirrors client_customer conf login_type = "username".
	UsernameLogin bool
	// Host is used to build a superuser's display email, as in PHP.
	Host string
}

// Authenticate returns the user for valid credentials or nil. Errors are
// returned only for infrastructure failures, never for bad credentials.
func (a *Authenticator) Authenticate(ctx context.Context, username, password string) (*User, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, nil
	}
	if isEmail(username) {
		return a.authenticateCustomer(ctx, username, password)
	}
	return a.authenticateSuperuser(ctx, username, password), nil
}

func isEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && addr.Name == ""
}

func (a *Authenticator) authenticateSuperuser(ctx context.Context, username, password string) *User {
	switch a.Type {
	case TypeFlat:
		if a.FlatUsername == "" || a.FlatPassword == "" {
			return nil
		}
		u := subtle.ConstantTimeCompare([]byte(username), []byte(a.FlatUsername))
		p := subtle.ConstantTimeCompare([]byte(password), []byte(a.FlatPassword))
		if u&p != 1 {
			return nil
		}
		return &User{Username: username, Email: username + "@flat", Superuser: true}
	default: // postgresql
		if !a.Store.CheckCredentials(ctx, username, password) {
			return nil
		}
		return &User{Username: username, Email: username + "@" + a.Host, Superuser: true}
	}
}

func (a *Authenticator) authenticateCustomer(ctx context.Context, login, password string) (*User, error) {
	var (
		list []model.Customer
		err  error
	)
	if a.UsernameLogin {
		list, err = a.Store.CustomersByUsername(ctx, login)
	} else {
		list, err = a.Store.CustomersByEmail(ctx, login)
	}
	if err != nil {
		return nil, err
	}
	c := pickCustomer(list)
	if c == nil || !passwordMatches(c.Password, password) || !statusAllowsLogin(c.Status) {
		return nil, nil
	}
	ok, err := a.Store.IsBackofficeUser(ctx, c.ID)
	if err != nil || !ok {
		return nil, err
	}
	return &User{
		ID:       c.ID,
		Username: c.Username,
		Email:    c.Email,
		Name:     strings.TrimSpace(c.FirstName + " " + c.LastName),
	}, nil
}

// pickCustomer mirrors client_customer::getClientByEmail(): a single match is
// used whatever its status; with several, the newest that is neither deleted
// (4) nor a guest (5). list must be ordered newest first.
func pickCustomer(list []model.Customer) *model.Customer {
	if len(list) == 1 {
		return &list[0]
	}
	for i := range list {
		if list[i].Status != 4 && list[i].Status != 5 {
			return &list[i]
		}
	}
	return nil
}

// statusAllowsLogin mirrors client_customer::login(): 0 disabled,
// 3 newsletter only, 4 deleted.
func statusAllowsLogin(status int) bool {
	return status != 0 && status != 3 && status != 4
}

// passwordMatches compares against the unsalted MD5 hex the PHP version stores.
func passwordMatches(storedMD5, password string) bool {
	sum := md5.Sum([]byte(password))
	given := hex.EncodeToString(sum[:])
	stored := strings.ToLower(strings.TrimSpace(storedMD5))
	return subtle.ConstantTimeCompare([]byte(given), []byte(stored)) == 1
}
