package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/sessions"
)

const (
	sessionName    = "hanabi_session"
	adminKey       = "admin_id"
	userKey        = "username"
	csrfKey        = "csrf"
	credKey        = "credential_unlocked_until"
	maxAge         = 7 * 24 * 60 * 60
	credentialIdle = 30 * time.Minute
)

type SessionManager struct {
	store  *sessions.CookieStore
	secure bool
}

type Session struct {
	AdminID  string
	Username string
	CSRF     string
}

func NewSessionManager(secret []byte, secure bool) *SessionManager {
	store := sessions.NewCookieStore(secret)
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	return &SessionManager{store: store, secure: secure}
}

func (m *SessionManager) Current(r *http.Request) (Session, bool, error) {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return Session{}, false, nil
	}
	adminID, _ := sess.Values[adminKey].(string)
	username, _ := sess.Values[userKey].(string)
	csrf, _ := sess.Values[csrfKey].(string)
	if csrf == "" {
		return Session{}, false, nil
	}
	return Session{AdminID: adminID, Username: username, CSRF: csrf}, adminID != "", nil
}

func (m *SessionManager) EnsureCSRF(w http.ResponseWriter, r *http.Request) (string, error) {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return "", err
	}
	if csrf, _ := sess.Values[csrfKey].(string); csrf != "" {
		return csrf, nil
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	sess.Values[csrfKey] = token
	if err := sess.Save(r, w); err != nil {
		return "", err
	}
	return token, nil
}

func (m *SessionManager) Login(w http.ResponseWriter, r *http.Request, adminID, username string) (string, error) {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return "", err
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	sess.Values = map[any]any{
		adminKey: adminID,
		userKey:  username,
		csrfKey:  token,
	}
	sess.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
	}
	if err := sess.Save(r, w); err != nil {
		return "", err
	}
	return token, nil
}

func (m *SessionManager) CredentialStatus(r *http.Request) (bool, int64) {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return false, 0
	}
	until := sessionInt64(sess.Values[credKey])
	if until <= time.Now().Unix() {
		return false, 0
	}
	return true, until
}

func (m *SessionManager) UnlockCredentials(w http.ResponseWriter, r *http.Request) (int64, error) {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return 0, err
	}
	if adminID, _ := sess.Values[adminKey].(string); adminID == "" {
		return 0, errors.New("not authenticated")
	}
	until := time.Now().Add(credentialIdle).Unix()
	sess.Values[credKey] = until
	if err := sess.Save(r, w); err != nil {
		return 0, err
	}
	return until, nil
}

func (m *SessionManager) RefreshCredentialAccess(w http.ResponseWriter, r *http.Request) (int64, bool, error) {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return 0, false, nil
	}
	until := sessionInt64(sess.Values[credKey])
	if until <= time.Now().Unix() {
		return 0, false, nil
	}
	next := time.Now().Add(credentialIdle).Unix()
	sess.Values[credKey] = next
	if err := sess.Save(r, w); err != nil {
		return 0, false, err
	}
	return next, true, nil
}

func (m *SessionManager) LockCredentials(w http.ResponseWriter, r *http.Request) error {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return nil
	}
	delete(sess.Values, credKey)
	return sess.Save(r, w)
}

func sessionInt64(value any) int64 {
	switch typed := value.(type) {
	case int64:
		return typed
	case int:
		return int64(typed)
	default:
		return 0
	}
}

func (m *SessionManager) UpdateUsername(w http.ResponseWriter, r *http.Request, username string) error {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return err
	}
	sess.Values[userKey] = username
	return sess.Save(r, w)
}

func (m *SessionManager) Logout(w http.ResponseWriter, r *http.Request) error {
	sess, err := m.store.Get(r, sessionName)
	if err != nil {
		return nil
	}
	sess.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
	}
	sess.Values = map[any]any{}
	return sess.Save(r, w)
}

func ValidateCSRF(expected, provided string) bool {
	if expected == "" || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

var ErrInvalidCredentials = errors.New("invalid credentials")
