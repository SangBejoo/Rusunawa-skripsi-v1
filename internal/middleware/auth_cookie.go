package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
)

// AuthCookieMiddleware: token travels ONLY in an httpOnly cookie.
// Bodies are stripped of embedded token fields; Secure is mandatory on
// production (non-localhost) origins; logout actually clears the cookie.
// Cookie -> Authorization header bridging enables Bearer-only REST gateways.
type AuthCookieMiddleware struct {
	domain string
	maxAge int
}

func NewAuthCookieMiddleware(domain string, secure bool, maxAge int) *AuthCookieMiddleware {
	return &AuthCookieMiddleware{domain: domain, maxAge: maxAge}
}

type LoginResponse struct {
	Token  string      `json:"token"`
	User   interface{} `json:"user"`
	Status interface{} `json:"status"`
}

func (m *AuthCookieMiddleware) isSecure(r *http.Request) bool {
	// Secure must be honored over any config default on non-localhost.
	if strings.Contains(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.") {
		return false
	}
	return true
}

func (m *AuthCookieMiddleware) writeCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	c := &http.Cookie{
		Name:     "authToken",
		Value:    value,
		HttpOnly: true,
		Secure:   m.isSecure(r),
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		MaxAge:   maxAge,
	}
	if m.domain != "" {
		c.Domain = m.domain
	}
	http.SetCookie(w, c)
}

func (m *AuthCookieMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isLogin := r.URL.Path == "/v1/auth/login" && r.Method == http.MethodPost
		isLogout := r.URL.Path == "/v1/auth/logout" && r.Method == http.MethodPost
		if isLogin || isLogout {
			rec := &responseRecorder{ResponseWriter: w, body: &bytes.Buffer{}}
			next.ServeHTTP(rec, r)
			if isLogout {
				m.writeCookie(w, r, "", -1)
			} else {
				var resp map[string]interface{}
				if err := json.Unmarshal(rec.body.Bytes(), &resp); err == nil {
					if tok, _ := resp["token"].(string); tok != "" {
						m.writeCookie(w, r, tok, m.maxAge)
					}
					// Strip token from body — clients must use the cookie.
					delete(resp, "token")
					rec.body.Reset()
					_ = json.NewEncoder(rec.body).Encode(resp)
				}
			}
			status := rec.statusCode
			if status == 0 {
				status = http.StatusOK
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write(rec.body.Bytes())
			return
		}
		if c, err := r.Cookie("authToken"); err == nil && c.Value != "" {
			r.Header.Set("Authorization", "Bearer "+c.Value)
		}
		next.ServeHTTP(w, r)
	})
}

type responseRecorder struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (r *responseRecorder) Write(b []byte) (int, error) { return r.body.Write(b) }
func (r *responseRecorder) WriteHeader(statusCode int)  { r.statusCode = statusCode }
