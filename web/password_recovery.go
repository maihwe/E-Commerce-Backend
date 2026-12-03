package web

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"e-commerce-backend/handlers"
	"e-commerce-backend/storage"
)

type recoveryPage struct {
	base
	Email   string
	Token   string
	Reset   bool
	Enabled bool
	Notice  string
}

func (s *Site) registerRecoveryPages(mux *http.ServeMux) {
	mux.HandleFunc("GET /shop/forgot-password", s.recoverPassword)
	mux.HandleFunc("POST /shop/forgot-password", s.formGuard(s.recoverPassword))
	mux.HandleFunc("GET /shop/reset-password", s.resetPassword)
	mux.HandleFunc("POST /shop/reset-password", s.formGuard(s.resetPassword))
}

func (s *Site) renderRecovery(w http.ResponseWriter, data recoveryPage, err error) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "strict-origin")
	status := http.StatusOK
	var invalid handlers.ValidationError
	switch {
	case err == nil:
	case errors.As(err, &invalid), errors.Is(err, storage.ErrInvalidPasswordReset):
		status = http.StatusBadRequest
		data.Error = err.Error()
	case errors.Is(err, handlers.ErrRecoveryUnavailable):
		status = http.StatusServiceUnavailable
		data.Error = err.Error()
	default:
		log.Printf("password recovery form: %v", err)
		status = http.StatusInternalServerError
		data.Error = "Password recovery is temporarily unavailable. Please try again."
	}
	s.render(w, status, recoveryFile, data)
}

func (s *Site) recoverPassword(w http.ResponseWriter, r *http.Request) {
	data := recoveryPage{base: s.baseFor(r, "Forgot password", "account"), Enabled: s.recovery != nil}
	var err error
	if r.Method == http.MethodPost {
		data.Email = strings.TrimSpace(r.FormValue("email"))
		err = s.recovery.Request(data.Email)
		if err == nil {
			data.Notice = handlers.PasswordResetNotice
		}
	} else if !data.Enabled {
		data.Notice = handlers.ErrRecoveryUnavailable.Error()
	}
	s.renderRecovery(w, data, err)
}

func (s *Site) resetPassword(w http.ResponseWriter, r *http.Request) {
	data := recoveryPage{base: s.baseFor(r, "Reset password", "account"), Reset: true}
	var err error
	if r.Method == http.MethodPost {
		data.Token = r.PostForm.Get("token")
		err = s.recovery.Reset(r.Context(), data.Token, r.PostForm.Get("password"))
		if err == nil {
			data.Notice = "Your password was reset. Sign in with your new password."
		}
	} else {
		data.Token = r.URL.Query().Get("token")
		err = s.recovery.Check(r.Context(), data.Token)
	}
	data.Enabled = !errors.Is(err, storage.ErrInvalidPasswordReset) && s.recovery != nil
	s.renderRecovery(w, data, err)
}
