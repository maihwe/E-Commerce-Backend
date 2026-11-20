package handlers

import (
	"bytes"
	"e-commerce-backend/storage"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHostedCookiesAreSecure(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	response := httptest.NewRecorder()
	if err := StartSession(response, 42); err != nil {
		t.Fatal(err)
	}
	cookie := response.Result().Cookies()[0]
	t.Cleanup(func() { storage.DeleteSession(cookie.Value) })
	if !cookie.Secure || !cookie.HttpOnly {
		t.Fatal("hosted cookie lacks secure attributes")
	}
	clear := httptest.NewRecorder()
	clearSessionCookie(clear)
	if !clear.Result().Cookies()[0].Secure {
		t.Fatal("logout must use matching cookie attributes")
	}
}

func TestLoginBodyIsBoundedBeforeDatabaseAccess(t *testing.T) {
	body := append(bytes.Repeat([]byte(" "), (1<<20)+1), []byte(`{"email":"owner@example.com","password":"password123"}`)...)
	response := httptest.NewRecorder()
	LoginHandler(nil)(response, httptest.NewRequest("POST", "/login", bytes.NewReader(body)))
	if response.Code != 400 {
		t.Fatalf("HTTP %d, want oversized body rejection", response.Code)
	}
}

func TestSignInThrottleSharesNormalizedAccountsAndExpires(t *testing.T) {
	limiter := loginLimiter{entries: make(map[string]loginWindow)}
	now := time.Now()
	for i := 0; i < 30; i++ {
		if !limiter.allow("Owner@example.com", now) {
			t.Fatal("budget ended early")
		}
	}
	if limiter.allow(" owner@EXAMPLE.com ", now) {
		t.Fatal("case changes bypassed the account budget")
	}
	if !limiter.allow("owner@example.com", now.Add(time.Minute)) {
		t.Fatal("budget did not expire")
	}
}
