package web

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Forms use the existing API handlers in this process. This preserves
// ownership checks, validation and the shared session without a loopback call.
type apiResponse struct {
	header http.Header
	status int
	bytes.Buffer
}

func (a *apiResponse) Header() http.Header { return a.header }
func (a *apiResponse) WriteHeader(status int) {
	if a.status == 0 {
		a.status = status
	}
}
func (a *apiResponse) Write(body []byte) (int, error) {
	if a.status == 0 {
		a.status = http.StatusOK
	}
	return a.Buffer.Write(body)
}

type apiFailure struct {
	Status  int
	Message string
}

func (s *Site) api(w http.ResponseWriter, r *http.Request, handler http.HandlerFunc, payload, target any) bool {
	if failure := callAPI(r, handler, payload, target); failure != nil {
		s.fail(w, r, failure.Status, failure.Message)
		return false
	}
	return true
}

func callAPI(r *http.Request, handler http.HandlerFunc, payload, target any) *apiFailure {
	req := r.Clone(r.Context())
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			return &apiFailure{http.StatusBadRequest, "Please check the values in your form."}
		}
		req.Body = io.NopCloser(bytes.NewReader(body))
		req.ContentLength = int64(len(body))
		req.Header.Set("Content-Type", "application/json")
	}
	response := &apiResponse{header: make(http.Header)}
	handler(response, req)
	if response.status == 0 {
		response.status = http.StatusOK
	}
	if response.status >= 400 {
		message := strings.TrimSpace(response.String())
		var failure struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(response.Bytes(), &failure) == nil && failure.Error != "" {
			message = failure.Error
		}
		if response.status >= 500 {
			log.Printf("storefront %s: HTTP %d: %s", r.URL.Path, response.status, message)
			message = "This action could not be completed. Please try again."
		}
		return &apiFailure{response.status, message}
	}
	if target != nil {
		if err := json.Unmarshal(response.Bytes(), target); err != nil {
			return &apiFailure{http.StatusInternalServerError, "The page could not be loaded."}
		}
	}
	return nil
}

func csrfToken(r *http.Request) string {
	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		return ""
	}
	digest := sha256.Sum256([]byte("storefront-form:" + cookie.Value))
	return hex.EncodeToString(digest[:])
}

// Authentication cookies alone do not authorize a cross-origin form.
func (s *Site) formGuard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = r.Header.Get("Referer")
		}
		if origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || !strings.EqualFold(parsed.Host, r.Host) {
				s.fail(w, r, http.StatusForbidden, "Please submit the form from this shop.")
				return
			}
		}
		if !parseForm(w, r) {
			return
		}
		if expected := csrfToken(r); expected != "" && subtle.ConstantTimeCompare([]byte(expected), []byte(r.PostForm.Get("csrf_token"))) != 1 {
			s.fail(w, r, http.StatusForbidden, "Your form has expired. Refresh the page and try again.")
			return
		}
		next(w, r)
	}
}

func formInt(r *http.Request, name string) int {
	number, _ := strconv.Atoi(r.PostForm.Get(name))
	return number
}

func (s *Site) action(handler http.HandlerFunc, payload func(*http.Request) any, destination func(*http.Request) string) http.HandlerFunc {
	return s.formGuard(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireUser(w, r); !ok {
			return
		}
		if s.api(w, r, handler, payload(r), nil) {
			http.Redirect(w, r, destination(r), http.StatusSeeOther)
		}
	})
}
