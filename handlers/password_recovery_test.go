package handlers

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"e-commerce-backend/database/testdb"
	"e-commerce-backend/models"
	"e-commerce-backend/storage"
	"e-commerce-backend/utils"
)

func TestPasswordRecoveryUsesOneExpiringLinkAndRevokesSessions(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := t.Context()
	const email = "password-reset-test@example.com"
	const oldPassword = "previous-password"
	const newPassword = "replacement-password"
	user, err := RegisterAccount(pool, "Shopper", email, oldPassword, models.RoleBuyer)
	if err != nil {
		t.Fatal(err)
	}

	var links []string
	recovery := PasswordRecovery{
		pool: pool, origin: &url.URL{Scheme: "https", Host: "mart.example.com"},
		send: func(_ context.Context, recipient, link string) error {
			if recipient != email {
				t.Fatalf("sent to unexpected address %q", recipient)
			}
			links = append(links, link)
			return nil
		},
	}
	for _, recipient := range []string{"unknown@example.com", email, email} {
		if err := recovery.issue(ctx, recipient); err != nil {
			t.Fatal(err)
		}
	}
	if len(links) != 1 {
		t.Fatalf("expected one reset email, got %d", len(links))
	}
	link, err := url.Parse(links[0])
	if err != nil || link.Host != "mart.example.com" || link.Path != "/shop/reset-password" {
		t.Fatal("the reset email needs a link on the configured storefront")
	}
	token := link.Query().Get("token")
	if err := recovery.Check(ctx, token); err != nil {
		t.Fatal(err)
	}
	staleUser, err := AuthenticateUser(pool, email, oldPassword)
	if err != nil {
		t.Fatal(err)
	}

	if err := storage.CreateSession(models.Session{Token: "old-memory-session", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, NOW() + INTERVAL '1 hour')`, utils.HashToken("old-durable-session"), user.ID); err != nil {
		t.Fatal(err)
	}
	if err := recovery.Reset(ctx, token, newPassword); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	if err := StartAuthenticatedSession(response, pool, staleUser); !errors.Is(err, ErrInvalidCredentials) || response.Header().Get("Set-Cookie") != "" {
		t.Fatalf("the previous password still issued a session after reset: %v", err)
	}
	if err := recovery.Reset(ctx, token, newPassword); !errors.Is(err, storage.ErrInvalidPasswordReset) {
		t.Fatalf("second use returned %v", err)
	}
	if _, err := AuthenticateUser(pool, email, oldPassword); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password returned %v", err)
	}
	if _, err := AuthenticateUser(pool, email, newPassword); err != nil {
		t.Fatal(err)
	}
	if _, exists := storage.GetSession("old-memory-session"); exists {
		t.Fatal("the old memory session still works")
	}
	var durableSessions int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, user.ID).Scan(&durableSessions); err != nil || durableSessions != 0 {
		t.Fatalf("found %d durable sessions after reset: %v", durableSessions, err)
	}

	if err := recovery.issue(ctx, email); err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Fatalf("expected a fresh reset link, received %d total", len(links))
	}
	if _, err := pool.Exec(ctx, `UPDATE password_resets SET expires_at = NOW() WHERE user_id = $1`, user.ID); err != nil {
		t.Fatal(err)
	}
	link, err = url.Parse(links[1])
	if err != nil {
		t.Fatal(err)
	}
	if err := recovery.Reset(ctx, link.Query().Get("token"), oldPassword); !errors.Is(err, storage.ErrInvalidPasswordReset) {
		t.Fatalf("expired link returned %v", err)
	}
}
