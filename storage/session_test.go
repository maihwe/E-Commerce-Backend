package storage

import (
	"context"
	"e-commerce-backend/database/testdb"
	"e-commerce-backend/models"
	"testing"
	"time"
)

func TestDatabaseSessionsPersistExpireAndRevoke(t *testing.T) {
	pool := testdb.Pool(t)
	user := mustUser(t, pool, "session-owner@example.com", models.RoleBuyer)
	UsePostgresSessions(pool)
	t.Cleanup(func() { UsePostgresSessions(nil) })
	token := "private-session-token-for-testing"
	if err := CreateSession(models.Session{Token: token, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := pool.QueryRow(context.Background(), `SELECT token_hash FROM sessions`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == token || len(stored) != 64 {
		t.Fatal("database must not store a replayable session token")
	}
	UsePostgresSessions(nil)
	UsePostgresSessions(pool)
	if session, ok := GetSession(token); !ok || session.UserID != user.ID {
		t.Fatal("session did not survive store reinitialization")
	}
	if err := CreateSession(models.Session{Token: "expired", UserID: user.ID, ExpiresAt: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := GetSession("expired"); ok {
		t.Fatal("expired session was accepted")
	}
	if err := DeleteSession(token); err != nil {
		t.Fatal(err)
	}
	if _, ok := GetSession(token); ok {
		t.Fatal("logout did not revoke session")
	}
	if err := CreateSession(models.Session{Token: token, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	DeleteSessionsForUser(user.ID)
	if _, ok := GetSession(token); ok {
		t.Fatal("user sessions were not revoked")
	}
}
