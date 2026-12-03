package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"time"

	"e-commerce-backend/storage"
	"e-commerce-backend/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

const PasswordResetNotice = "If that email has a Mart account, a password reset link will be sent."

var ErrRecoveryUnavailable = errors.New("Password reset email is currently unavailable. Please try again later.")

type PasswordRecovery struct {
	pool   *pgxpool.Pool
	origin *url.URL
	queue  chan string
	send   func(context.Context, string, string) error
}

func NewPasswordRecovery(ctx context.Context, pool *pgxpool.Pool) (*PasswordRecovery, error) {
	key := strings.TrimSpace(os.Getenv("RESEND_API_KEY"))
	from := strings.TrimSpace(os.Getenv("PASSWORD_RESET_FROM"))
	base := strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL"))
	if key == "" && from == "" && base == "" {
		return nil, nil
	}
	origin, err := url.Parse(base)
	if err != nil || origin.Hostname() == "" || origin.User != nil ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && origin.Hostname() == "localhost" && !utils.HostedMode())) ||
		strings.Trim(origin.Path, "/") != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return nil, errors.New("PUBLIC_BASE_URL must be the shop's HTTPS origin")
	}
	if _, err := mail.ParseAddress(from); err != nil || key == "" {
		return nil, errors.New("password recovery needs RESEND_API_KEY and a valid PASSWORD_RESET_FROM address")
	}
	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	recovery := &PasswordRecovery{
		pool: pool, origin: origin, queue: make(chan string, 64),
		send: func(ctx context.Context, recipient, link string) error {
			return sendResetEmail(ctx, client, key, from, recipient, link)
		},
	}
	go recovery.deliver(ctx)
	return recovery, nil
}

func (p *PasswordRecovery) Request(email string) error {
	if p == nil {
		return ErrRecoveryUnavailable
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if message := utils.ValidateEmail(email); message != "" {
		return ValidationError{Message: message}
	}
	select {
	case p.queue <- email:
		return nil
	default:
		return ErrRecoveryUnavailable
	}
}

func (p *PasswordRecovery) deliver(ctx context.Context) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case email := <-p.queue:
			job, cancel := context.WithTimeout(ctx, 12*time.Second)
			if err := p.issue(job, email); err != nil {
				log.Printf("password reset delivery: %v", err)
			}
			cancel()
		}
	}
}

func (p *PasswordRecovery) issue(ctx context.Context, email string) error {
	token, err := utils.GenerateSessionToken()
	if err != nil {
		return err
	}
	created, err := storage.StorePasswordReset(ctx, p.pool, email, utils.HashToken(token))
	if err != nil || !created {
		return err
	}
	link := p.origin.ResolveReference(&url.URL{
		Path: "/shop/reset-password", RawQuery: url.Values{"token": {token}}.Encode(),
	})
	return p.send(ctx, email, link.String())
}

func (p *PasswordRecovery) Check(ctx context.Context, token string) error {
	if p == nil || len(token) != 64 {
		return storage.ErrInvalidPasswordReset
	}
	exists, err := storage.PasswordResetExists(ctx, p.pool, utils.HashToken(token))
	if err == nil && !exists {
		return storage.ErrInvalidPasswordReset
	}
	return err
}

func (p *PasswordRecovery) Reset(ctx context.Context, token, password string) error {
	if err := p.Check(ctx, token); err != nil {
		return err
	}
	if message := utils.ValidatePassword(password); message != "" {
		return ValidationError{Message: message}
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	return storage.ApplyPasswordReset(ctx, p.pool, utils.HashToken(token), hash)
}

func sendResetEmail(ctx context.Context, client *http.Client, key, from, recipient, link string) error {
	body, err := json.Marshal(struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
	}{from, []string{recipient}, "Reset your Mart password", "Open this link to set a new password. It expires in 30 minutes.\n\n" + link + "\n\nIf you did not ask to reset your password, you can ignore this email."})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("email provider returned HTTP %d", resp.StatusCode)
	}
	return nil
}
