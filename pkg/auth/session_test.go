package auth

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInvalidSessionCookieIsRecovered(t *testing.T) {
	manager := NewSessionManager(bytes.Repeat([]byte("s"), 32), false)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	request.Header.Set("Cookie", "hanabi_session=invalid-cookie-value")
	response := httptest.NewRecorder()

	token, err := manager.EnsureCSRF(response, request)
	if err != nil {
		t.Fatalf("EnsureCSRF with invalid cookie: %v", err)
	}
	if token == "" {
		t.Fatal("expected a CSRF token")
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "hanabi_session" || cookies[0].Value == "" {
		t.Fatalf("expected a fresh session cookie, got %v", cookies)
	}

	nextRequest := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	nextRequest.AddCookie(cookies[0])
	session, authenticated, err := manager.Current(nextRequest)
	if err != nil {
		t.Fatalf("Current with refreshed cookie: %v", err)
	}
	if authenticated || session.CSRF != token {
		t.Fatalf("refreshed session = %+v, authenticated=%v, want CSRF %q", session, authenticated, token)
	}
}

func TestInvalidSessionCookieDoesNotBreakLoginFlow(t *testing.T) {
	manager := NewSessionManager(bytes.Repeat([]byte("s"), 32), false)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	request.Header.Set("Cookie", "hanabi_session=invalid-cookie-value")
	response := httptest.NewRecorder()

	token, err := manager.Login(response, request, "admin-id", "admin")
	if err != nil {
		t.Fatalf("Login with invalid cookie: %v", err)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "hanabi_session" {
		t.Fatalf("expected login cookie, got %v", cookies)
	}
	nextRequest := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	nextRequest.AddCookie(cookies[0])
	session, authenticated, err := manager.Current(nextRequest)
	if err != nil || !authenticated || session.AdminID != "admin-id" || session.CSRF != token {
		t.Fatalf("login session = %+v authenticated=%v err=%v", session, authenticated, err)
	}
}
