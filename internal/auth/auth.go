// Package auth holds the single-admin password check (argon2id) and a
// stateless, HMAC-signed session cookie. No session table: rotate
// SESSION_KEY to revoke every session.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	CookieName = "adm"
	SessionTTL = 7 * 24 * time.Hour
)

// argon2id parameters (OWASP baseline: m=19 MiB, t=2, p=1).
const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
	argonKeyLen  = 32
)

// HashPassword returns a PHC-style "$argon2id$v=19$m=…,t=…,p=…$salt$hash".
func HashPassword(pw string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// CheckPassword verifies pw against a hash from HashPassword in constant time.
func CheckPassword(encoded, pw string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m uint32
	var t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// Sessions signs and verifies admin session cookies.
type Sessions struct {
	key    []byte
	secure bool
}

func NewSessions(key []byte, secure bool) *Sessions {
	return &Sessions{key: key, secure: secure}
}

func (s *Sessions) sign(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte("session:" + payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Login sets a session cookie valid for SessionTTL.
func (s *Sessions) Login(w http.ResponseWriter) {
	exp := strconv.FormatInt(time.Now().Add(SessionTTL).Unix(), 10)
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    exp + "." + s.sign(exp),
		Path:     "/",
		MaxAge:   int(SessionTTL / time.Second),
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteStrictMode,
	})
}

func (s *Sessions) Logout(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode,
	})
}

var errBadSession = errors.New("bad session")

func (s *Sessions) verify(v string) error {
	exp, sig, ok := strings.Cut(v, ".")
	if !ok {
		return errBadSession
	}
	if !hmac.Equal([]byte(sig), []byte(s.sign(exp))) {
		return errBadSession
	}
	n, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || time.Now().Unix() > n {
		return errBadSession
	}
	return nil
}

// IsAdmin reports whether r carries a valid admin session.
func (s *Sessions) IsAdmin(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	return err == nil && s.verify(c.Value) == nil
}

// MAC returns a keyed hash of v (used to pseudonymize IPs).
func (s *Sessions) MAC(v string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte("mac:" + v))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:16])
}
