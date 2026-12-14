package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// Sessions stores the authenticated user in an HMAC-signed cookie. Nothing is
// written to the database (common_session is left to the PHP version).
type Sessions struct {
	Secret     []byte
	CookieName string
	TTL        time.Duration
	now        func() time.Time
}

type sessionPayload struct {
	User
	Exp int64 `json:"exp"`
}

func (s *Sessions) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *Sessions) sign(data string) string {
	m := hmac.New(sha256.New, s.Secret)
	m.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Encode returns the signed cookie value for a user.
func (s *Sessions) Encode(u User) (string, error) {
	raw, err := json.Marshal(sessionPayload{User: u, Exp: s.clock().Add(s.TTL).Unix()})
	if err != nil {
		return "", err
	}
	data := base64.RawURLEncoding.EncodeToString(raw)
	return data + "." + s.sign(data), nil
}

// Decode verifies a cookie value and returns the user, or nil.
func (s *Sessions) Decode(value string) *User {
	data, sig, ok := strings.Cut(value, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(data))) {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		return nil
	}
	var p sessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil
	}
	if s.clock().Unix() >= p.Exp {
		return nil
	}
	return &p.User
}

// User returns the user of the request's session, or nil.
func (s *Sessions) User(r *http.Request) *User {
	c, err := r.Cookie(s.CookieName)
	if err != nil {
		return nil
	}
	return s.Decode(c.Value)
}

// Start sets the session cookie.
func (s *Sessions) Start(w http.ResponseWriter, r *http.Request, u User) error {
	v, err := s.Encode(u)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     s.CookieName,
		Value:    v,
		Path:     "/",
		MaxAge:   int(s.TTL.Seconds()),
		HttpOnly: true,
		Secure:   IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

// End clears the session cookie.
func (s *Sessions) End(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// IsHTTPS reports whether the request reached the site over HTTPS, directly
// or through a proxy that sets X-Forwarded-Proto.
func IsHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
