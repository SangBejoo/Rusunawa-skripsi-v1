package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/config"
)

// PaymentMiddleware handles authentication and authorization for payment endpoints
type PaymentMiddleware struct {
	authConfig   *config.AuthConfig
	midtransConf *config.MidtransConfig
}

// NewPaymentMiddleware creates a new payment middleware
func NewPaymentMiddleware(authConfig *config.AuthConfig, midtransConf *config.MidtransConfig) *PaymentMiddleware {
	return &PaymentMiddleware{
		authConfig:   authConfig,
		midtransConf: midtransConf,
	}
}

// AuthMiddleware validates JWT tokens for protected endpoints
func (m *PaymentMiddleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header is required", http.StatusUnauthorized)
			return
		}

		// Extract the token from the Authorization header
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
			http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
			return
		}
		token := tokenParts[1]

		// Validate the token using the JWT service
		claims, err := m.validateToken(token)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Add claims to request context
		ctx := context.WithValue(r.Context(), "claims", claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// validateToken validates the JWT token and returns the claims
func (m *PaymentMiddleware) validateToken(token string) (map[string]interface{}, error) {
	// Implement token validation logic here
	// This is a placeholder - you should use a proper JWT library

	// Example implementation:
	// return m.authConfig.ValidateToken(token)

	// For now, we'll return a simple mock implementation
	if token == "" {
		return nil, fmt.Errorf("empty token")
	}

	// In a real implementation, you would verify the token signature and expiration
	claims := map[string]interface{}{
		"sub":  "user123",
		"role": "admin",
	}

	return claims, nil
}

// AdminOnlyMiddleware ensures only admin users can access the endpoint
func (m *PaymentMiddleware) AdminOnlyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get claims from context (set by AuthMiddleware)
		claims, ok := r.Context().Value("claims").(map[string]interface{})
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check if user has admin role
		role, ok := claims["role"].(string)
		if !ok || role != "admin" {
			http.Error(w, "Admin access required", http.StatusForbidden)
			return
		}

		// User is admin, proceed
		next.ServeHTTP(w, r)
	})
}

// MidtransWebhookAuth authenticates webhook requests from Midtrans
func (m *PaymentMiddleware) MidtransWebhookAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get signature key from request header or body
		signatureKey := r.Header.Get("X-Signature-Key")

		// If signature key is not in header, try to get it from the request body
		if signatureKey == "" {
			// Read the request body
			var requestBody map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
				http.Error(w, "Invalid request body", http.StatusBadRequest)
				return
			}

			// Get signature key from request body
			if sk, ok := requestBody["signature_key"].(string); ok {
				signatureKey = sk
			}
		}

		// Validate signature key
		if !m.validateMidtransSignature(signatureKey) {
			http.Error(w, "Invalid signature key", http.StatusUnauthorized)
			return
		}

		// Signature is valid, proceed
		next.ServeHTTP(w, r)
	}
}

// validateMidtransSignature validates the signature key from Midtrans
func (m *PaymentMiddleware) validateMidtransSignature(signatureKey string) bool {
	// Get the server key from config
	serverKey := m.getMidtransServerKey()

	// In a real implementation, you would verify the signature against your Midtrans configuration
	// This is a simplified implementation
	return signatureKey != "" && serverKey != ""
}

// getMidtransServerKey retrieves the Midtrans server key from configuration
func (m *PaymentMiddleware) getMidtransServerKey() string {
	// This should get the server key from your configuration
	// return m.authConfig.GetMidtransServerKey()

	// For now, return a placeholder
	if m.midtransConf != nil {
		return m.midtransConf.ServerKey
	}
	return ""
}

// HandleUploadReceipt handles file uploads for payment receipts
func (m *PaymentMiddleware) HandleUploadReceipt(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if the request is a multipart form
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
			http.Error(w, "Request must be a multipart form", http.StatusBadRequest)
			return
		}

		// Check if the form has the file field
		if _, _, err := r.FormFile("receipt"); err != nil {
			http.Error(w, "Receipt file is required", http.StatusBadRequest)
			return
		}

		// Form looks good, proceed
		next.ServeHTTP(w, r)
	}
}

// RegisterHandler registers a handler function for a specific HTTP method and path
type RegisterHandler func(method, path string, handler http.HandlerFunc)

// RegisterRoutes registers payment middleware routes
func (m *PaymentMiddleware) RegisterRoutes(registerHandler RegisterHandler) {
	// Protected endpoint requiring authentication
	registerHandler("POST", "/api/payments/upload-receipt",
		m.wrapWithMiddlewares(
			func(w http.ResponseWriter, r *http.Request) {
				// This will be replaced by your actual handler
				w.Write([]byte("Receipt upload endpoint"))
			},
			m.AuthMiddleware,
			m.handleMultipartForm,
		),
	)

	// Webhook endpoint - no auth required for Midtrans callback
	registerHandler("POST", "/api/webhooks/midtrans",
		m.MidtransWebhookAuth(
			func(w http.ResponseWriter, r *http.Request) {
				// This will be replaced by your actual handler
				w.Write([]byte("Midtrans webhook endpoint"))
			},
		),
	)

	// Admin-only endpoint example
	registerHandler("GET", "/api/admin/payments/pending",
		m.wrapWithMiddlewares(
			func(w http.ResponseWriter, r *http.Request) {
				// This will be replaced by your actual handler
				w.Write([]byte("Admin pending payments endpoint"))
			},
			m.AuthMiddleware,
			m.AdminOnlyMiddleware,
		),
	)
}

// Helper middleware to handle multipart forms
func (m *PaymentMiddleware) handleMultipartForm(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "Invalid multipart form", http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Helper to wrap a handler with multiple middlewares
func (m *PaymentMiddleware) wrapWithMiddlewares(handler http.HandlerFunc, middlewares ...func(http.Handler) http.Handler) http.HandlerFunc {
	var wrapped http.Handler = handler

	// Apply middlewares in reverse order (last middleware is applied first)
	for i := len(middlewares) - 1; i >= 0; i-- {
		wrapped = middlewares[i](wrapped)
	}

	return wrapped.(http.HandlerFunc)
}
