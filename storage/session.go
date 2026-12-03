package storage

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"e-commerce-backend/models"
	"e-commerce-backend/utils"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Development sessions live in memory. Hosted deployments configure
// PostgreSQL so sessions survive service restarts.
//
// sessionsMutex protects the map because HTTP handlers
// run concurrently, and Go maps are not safe for
// simultaneous reads and writes.
var sessions = make(map[string]models.Session)
var sessionsMutex sync.RWMutex

var sessionPool *pgxpool.Pool

// Hosted services share persistent sessions. Development and isolated tests
// retain the in-memory store unless a database store is explicitly configured.
func UsePostgresSessions(pool *pgxpool.Pool) {
	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()
	sessionPool = pool
}

func sessionDatabase() *pgxpool.Pool {
	sessionsMutex.RLock()
	defer sessionsMutex.RUnlock()
	return sessionPool
}

func sessionHash(token string) string {
	return utils.HashToken(token)
}

// CreateSession stores a new session so that later
// requests carrying its token can be recognised.
func CreateSession(session models.Session) error {
	if pool := sessionDatabase(); pool != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := pool.Exec(ctx, `INSERT INTO sessions(token_hash, user_id, expires_at) VALUES($1,$2,$3)`, sessionHash(session.Token), session.UserID, session.ExpiresAt)
		return err
	}

	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()

	sessions[session.Token] = session
	return nil
}

// GetSession looks up a session by its token.
//
// The second return value reports whether the
// session was found.
func GetSession(token string) (models.Session, bool) {
	if pool := sessionDatabase(); pool != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		session := models.Session{Token: token}
		err := pool.QueryRow(ctx, `SELECT user_id, expires_at FROM sessions WHERE token_hash=$1 AND expires_at>NOW()`, sessionHash(token)).Scan(&session.UserID, &session.ExpiresAt)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("session lookup: %v", err)
		}
		return session, err == nil
	}

	sessionsMutex.RLock()
	defer sessionsMutex.RUnlock()

	session, exists := sessions[token]

	if !exists {
		return models.Session{}, false
	}

	return session, true
}

// DeleteSession removes one session, which logs
// that user out.
func DeleteSession(token string) error {
	if pool := sessionDatabase(); pool != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, sessionHash(token))
		return err
	}

	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()

	delete(sessions, token)
	return nil
}

// DeleteSessionsForUser removes all active sessions
// belonging to a specific user.
//
// This is used when an account's role changes, so that
// an old session cannot keep using the previous
// privileges.
func DeleteSessionsForUser(userID int) {
	if pool := sessionDatabase(); pool != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, `DELETE FROM sessions WHERE user_id=$1`, userID); err != nil {
			log.Printf("session revocation: %v", err)
		}
		return
	}
	deleteMemorySessionsForUser(userID)
}

func deleteMemorySessionsForUser(userID int) {
	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()

	for token, session := range sessions {

		if session.UserID == userID {
			delete(sessions, token)
		}
	}
}

func RunSessionCleanup(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if pool := sessionDatabase(); pool != nil {
				queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				if _, err := pool.Exec(queryCtx, `DELETE FROM sessions WHERE expires_at<=NOW()`); err != nil {
					log.Printf("session cleanup: %v", err)
				}
				cancel()
			} else {
				sessionsMutex.Lock()
				for token, session := range sessions {
					if !session.ExpiresAt.After(time.Now()) {
						delete(sessions, token)
					}
				}
				sessionsMutex.Unlock()
			}
		}
	}
}
