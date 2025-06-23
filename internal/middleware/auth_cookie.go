package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// AuthCookieMiddleware handles setting httpOnly cookies for authentication responses
type AuthCookieMiddleware struct {
	domain string
	secure bool
	maxAge int
}

// NewAuthCookieMiddleware creates a new cookie middleware
func NewAuthCookieMiddleware(domain string, secure bool, maxAge int) *AuthCookieMiddleware {
	return &AuthCookieMiddleware{
		domain: domain,
		secure: secure,
		maxAge: maxAge,
	}
}

// LoginResponse represents the expected login response structure
type LoginResponse struct {
	Token  string      `json:"token"`
	User   interface{} `json:"user"`
	Status interface{} `json:"status"`
}

// ModifiedLoginResponse represents the response without token
type ModifiedLoginResponse struct {
	User   interface{} `json:"user"`
	Status interface{} `json:"status"`
}

// Handler wraps HTTP handlers to intercept auth responses
func (m *AuthCookieMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if this is a login or auth-related request
		if r.URL.Path == "/v1/auth/login" && r.Method == "POST" {
			// Capture the response
			recorder := &responseRecorder{
				ResponseWriter: w,
				body:           &bytes.Buffer{},
			}

			// Call the next handler
			next.ServeHTTP(recorder, r)

			// Parse the response
			var loginResp LoginResponse
			if err := json.Unmarshal(recorder.body.Bytes(), &loginResp); err == nil && loginResp.Token != "" { // Set httpOnly cookie
				cookie := &http.Cookie{
					Name:     "authToken",
					Value:    loginResp.Token,
					HttpOnly: true,
					Secure:   m.secure,
					SameSite: http.SameSiteStrictMode,
					Path:     "/",
					MaxAge:   m.maxAge,
				}
				if m.domain != "" {
					cookie.Domain = m.domain
				}
				w.Header().Set("Set-Cookie", cookie.String()) // Return original response WITH token (hybrid approach)
				w.Header().Set("Content-Type", "application/json")
				statusCode := recorder.statusCode
				if statusCode == 0 {
					statusCode = http.StatusOK // Default to 200 if no status was set
				}
				w.WriteHeader(statusCode)
				w.Write(recorder.body.Bytes())
				return
			}

			// If not a login response, write original response
			statusCode := recorder.statusCode
			if statusCode == 0 {
				statusCode = http.StatusOK // Default to 200 if no status was set
			}
			w.WriteHeader(statusCode)
			w.Write(recorder.body.Bytes())
			return
		}

		// For logout requests
		if r.URL.Path == "/v1/auth/logout" && r.Method == "POST" {
			// Clear the cookie
			cookie := &http.Cookie{
				Name:     "authToken",
				Value:    "",
				HttpOnly: true,
				Secure:   m.secure,
				SameSite: http.SameSiteStrictMode,
				Path:     "/",
				MaxAge:   -1, // Delete cookie
			}
			if m.domain != "" {
				cookie.Domain = m.domain
			}
			w.Header().Set("Set-Cookie", cookie.String())
		}

		// For other requests, add Authorization header from cookie
		if cookie, err := r.Cookie("authToken"); err == nil && cookie.Value != "" {
			r.Header.Set("Authorization", "Bearer "+cookie.Value)
		}

		// Continue with the original request
		next.ServeHTTP(w, r)
	})
}

// responseRecorder captures the response for modification
type responseRecorder struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	return r.body.Write(b)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
}
