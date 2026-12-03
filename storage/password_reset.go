package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidPasswordReset = errors.New("This password reset link is invalid or has expired.")

func StorePasswordReset(ctx context.Context, pool *pgxpool.Pool, email, tokenHash string) (bool, error) {
	result, err := pool.Exec(ctx, `
		INSERT INTO password_resets (user_id, token_hash, expires_at)
		SELECT id, $2, NOW() + INTERVAL '30 minutes' FROM users WHERE email = $1
		ON CONFLICT (user_id) DO UPDATE
		SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at
		WHERE password_resets.expires_at <= NOW() + INTERVAL '25 minutes'`, email, tokenHash)
	return result.RowsAffected() == 1, err
}

func PasswordResetExists(ctx context.Context, pool *pgxpool.Pool, tokenHash string) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM password_resets WHERE token_hash = $1 AND expires_at > NOW()
	)`, tokenHash).Scan(&exists)
	return exists, err
}

func ApplyPasswordReset(ctx context.Context, pool *pgxpool.Pool, tokenHash, passwordHash string) error {
	var userID int
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `DELETE FROM password_resets
			WHERE token_hash = $1 AND expires_at > NOW()
			RETURNING user_id`, tokenHash).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidPasswordReset
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, passwordHash, userID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
		return err
	})
	if err == nil {
		deleteMemorySessionsForUser(userID)
	}
	return err
}
