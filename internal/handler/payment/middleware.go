package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
)

// MidtransWebhookMiddleware processes HTTP webhooks from Midtrans
type MidtransWebhookMiddleware struct {
	paymentUseCase PaymentUseCase
	midtransClient midtrans.Client
	logEnabled     bool
}

// NewMidtransWebhookMiddleware creates a new midtrans webhook middleware
func NewMidtransWebhookMiddleware(useCase PaymentUseCase, midtransClient midtrans.Client, logEnabled bool) *MidtransWebhookMiddleware {
	return &MidtransWebhookMiddleware{
		paymentUseCase: useCase,
		midtransClient: midtransClient,
		logEnabled:     logEnabled,
	}
}

// HandleMidtransWebhook handles HTTP webhooks from Midtrans
func (m *MidtransWebhookMiddleware) HandleMidtransWebhook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	
	// Log webhook arrival FIRST THING
	fmt.Printf("\n🔔 ========================================\n")
	fmt.Printf("🔔 WEBHOOK RECEIVED at %s\n", time.Now().Format("2006-01-02 15:04:05.000"))
	fmt.Printf("🔔 Method: %s\n", r.Method)
	fmt.Printf("🔔 Path: %s\n", r.RequestURI)
	fmt.Printf("🔔 Headers: %v\n", r.Header)
	fmt.Printf("🔔 ========================================\n\n")
	
	// Add timeout to prevent hanging requests on Railway
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	
	// Create new request with timeout context
	r = r.WithContext(ctx)

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "invalid request"})
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(body)) // Replace the body for future use

	// Log the raw request if enabled
	if m.logEnabled {
		log.Printf("📥 Raw Midtrans webhook received (%d bytes):\n%s", len(body), string(body))
	}

	// Parse the JSON notification
	var notification map[string]interface{}
	if err := json.Unmarshal(body, &notification); err != nil {
		log.Printf("Error parsing notification: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "invalid JSON"})
		return
	}

	// Extract necessary fields
	orderID, _ := notification["order_id"].(string)
	transactionID, _ := notification["transaction_id"].(string)
	transactionStatus, _ := notification["transaction_status"].(string)
	statusCode, _ := notification["status_code"].(string)
	paymentType, _ := notification["payment_type"].(string)
	signatureKey, _ := notification["signature_key"].(string)

	// Extract gross amount
	var grossAmount float64
	if amount, ok := notification["gross_amount"].(string); ok {
		if _, err := fmt.Sscanf(amount, "%f", &grossAmount); err != nil {
			grossAmount = 0
		}
	} else if amount, ok := notification["gross_amount"].(float64); ok {
		grossAmount = amount
	}

	// Parse transaction time
	var transactionTime time.Time
	if timeStr, ok := notification["transaction_time"].(string); ok {
		if t, err := time.Parse("2006-01-02 15:04:05", timeStr); err == nil {
			transactionTime = t
		} else {
			transactionTime = time.Now()
		}
	} else {
		transactionTime = time.Now()
	}

	// Convert the notification to JSON string for logging
	rawNotification, _ := json.Marshal(notification)

	// Create the callback entity
	callback := entity.MidtransCallback{
		OrderID:           orderID,
		TransactionID:     transactionID,
		StatusCode:        statusCode,
		TransactionStatus: transactionStatus,
		PaymentType:       paymentType,
		GrossAmount:       grossAmount,
		TransactionTime:   transactionTime,
		SignatureKey:      signatureKey,
		RawNotification:   string(rawNotification),
	}

	// Process the callback
	log.Printf("🔍 Processing Midtrans callback - Order: %s, Status: %s, Amount: %.2f, TxID: %s",
		orderID, transactionStatus, grossAmount, transactionID)
	
	payment, invoice, err := m.paymentUseCase.HandleMidtransCallback(r.Context(), callback)
	if err != nil {
		log.Printf("❌ Error processing callback: %v", err)
		fmt.Printf("❌ [ERROR] Callback processing failed:\n%+v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		errorResp := map[string]string{
			"status":  "error",
			"message": "internal server error",
			"details": fmt.Sprintf("%v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(errorResp)
		return
	}
	
	if payment == nil {
		log.Printf("⚠️  Callback processed but payment is nil - Order: %s", orderID)
	}

	// Prepare response
	response := map[string]interface{}{
		"status":   "success",
		"message":  "Callback processed successfully",
		"order_id": orderID,
	}

	// Add payment status if available
	if payment != nil {
		response["payment_status"] = string(payment.Status)
		response["payment_id"] = payment.ID
	}

	// Add invoice status if available
	if invoice != nil {
		response["invoice_status"] = string(invoice.Status)
		response["invoice_id"] = invoice.ID
	}

	// Log processing time
	if m.logEnabled {
		fmt.Printf("✅ [DONE] Processed Midtrans webhook for order %s in %v\n\n", orderID, time.Since(start))
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleMidtransCallback handles GET requests with query parameters from Midtrans frontend redirects
func (m *MidtransWebhookMiddleware) HandleMidtransCallback(w http.ResponseWriter, r *http.Request) {
	// Log incoming GET request
	fmt.Printf("\n🔔 ========================================\n")
	fmt.Printf("🔔 CALLBACK REDIRECT RECEIVED at %s\n", time.Now().Format("2006-01-02 15:04:05.000"))
	fmt.Printf("🔔 Method: GET (Browser Redirect)\n")
	fmt.Printf("🔔 Path: %s\n", r.RequestURI)
	fmt.Printf("🔔 ========================================\n\n")
	
	// Parse query parameters
	orderID := r.URL.Query().Get("order_id")
	transactionID := r.URL.Query().Get("transaction_id")
	statusCode := r.URL.Query().Get("status_code")
	transactionStatus := r.URL.Query().Get("transaction_status")

	// Log the request if enabled
	if m.logEnabled {
		log.Printf("Midtrans callback received via GET: order_id=%s, transaction_id=%s, status_code=%s, transaction_status=%s",
			orderID, transactionID, statusCode, transactionStatus)
	}

	// Create a basic callback entity from query parameters
	callback := entity.MidtransCallback{
		OrderID:           orderID,
		TransactionID:     transactionID, // Extract transaction_id from query params (may be empty for older redirects)
		StatusCode:        statusCode,
		TransactionStatus: transactionStatus,
		PaymentType:       "unknown", // Not provided in GET request
		GrossAmount:       0,         // Not provided in GET request
		TransactionTime:   time.Now(),
		SignatureKey:      "", // Not provided in GET request
		RawNotification:   fmt.Sprintf("GET callback: order_id=%s, transaction_id=%s, status_code=%s, transaction_status=%s", orderID, transactionID, statusCode, transactionStatus),
	}
	// Process the callback (this will update the payment status)
	payment, _, err := m.paymentUseCase.HandleMidtransCallback(r.Context(), callback)
	if err != nil {
		log.Printf("Error processing GET callback: %v", err)

		// Return HTML response for frontend
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `
			<html>
			<head><title>Payment Status</title></head>
			<body>
				<h1>Payment Processing Error</h1>
				<p>There was an error processing your payment. Please contact support.</p>
				<script>
					setTimeout(function() {
						window.close();
					}, 3000);
				</script>
			</body>
			</html>
		`)
		return
	}

	// Determine status message
	statusMessage := "Payment completed successfully"
	switch transactionStatus {
case "settlement", "capture":
		statusMessage = "Payment completed successfully"
	case "pending":
		statusMessage = "Payment is being processed"
	case "deny", "cancel", "expire":
		statusMessage = "Payment failed or was cancelled"
	}
	// Return HTML response for frontend
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `
		<html>
		<head>
			<title>Payment Status</title>
			<style>
				body { 
					font-family: Arial, sans-serif; 
					text-align: center; 
					padding: 50px; 
					background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
					color: white;
					margin: 0;
				}
				.container {
					background: white;
					color: #333;
					border-radius: 10px;
					padding: 40px;
					box-shadow: 0 4px 15px rgba(0,0,0,0.1);
					max-width: 500px;
					margin: 0 auto;
				}
				.success { color: #28a745; }
				.pending { color: #ffc107; }
				.failed { color: #dc3545; }
				.btn {
					display: inline-block;
					padding: 12px 24px;
					margin: 10px;
					border: none;
					border-radius: 5px;
					cursor: pointer;
					text-decoration: none;
					font-size: 16px;
					transition: background 0.3s;
				}
				.btn-primary {
					background: #007bff;
					color: white;
				}
				.btn-primary:hover {
					background: #0056b3;
				}
				.btn-secondary {
					background: #6c757d;
					color: white;
				}
				.btn-secondary:hover {
					background: #545b62;
				}
				.countdown {
					font-size: 14px;
					color: #666;
					margin-top: 20px;
				}
			</style>
		</head>
		<body>
			<div class="container">
				<h1 class="%s">%s</h1>
				<p><strong>Order ID:</strong> %s</p>
				<p><strong>Status:</strong> %s</p>
				
				<div style="margin-top: 30px;">
					<a href="/tenant/dashboard" class="btn btn-primary">Back to Dashboard</a>
					<button onclick="closeWindow()" class="btn btn-secondary">Close Window</button>
				</div>
				
				<div class="countdown">
					<p>This window will automatically redirect to dashboard in <span id="countdown">10</span> seconds</p>
				</div>
			</div>
			
			<script>
				let countdown = 10;
				const countdownElement = document.getElementById('countdown');
				
				// Update countdown every second
				const timer = setInterval(function() {
					countdown--;
					countdownElement.textContent = countdown;
					
					if (countdown <= 0) {
						clearInterval(timer);
						redirectToDashboard();
					}
				}, 1000);
				
				// Function to redirect to dashboard
				function redirectToDashboard() {
					// Try to redirect parent window first
					if (window.opener && !window.opener.closed) {
						window.opener.location.href = '/tenant/dashboard';
						window.close();
					} else {
						// If no parent window, redirect current window
						window.location.href = '/tenant/dashboard';
					}
				}
				
				// Function to close window
				function closeWindow() {
					// Communicate with parent window first
					if (window.opener && !window.opener.closed) {
						window.opener.postMessage({
							type: 'payment_callback',
							order_id: '%s',
							status: '%s',
							payment_id: %d,
							action: 'close'
						}, '*');
					}
					window.close();
				}
				
				// Communicate payment result with parent window
				if (window.opener && !window.opener.closed) {
					window.opener.postMessage({
						type: 'payment_callback',
						order_id: '%s',
						status: '%s',
						payment_id: %d,
						action: 'success'
					}, '*');
				}
			</script>
		</body>
		</html>
	`, getStatusClass(transactionStatus), statusMessage, orderID, transactionStatus, orderID, transactionStatus, getPaymentID(payment), orderID, transactionStatus, getPaymentID(payment))
}

// Helper functions
func getStatusClass(status string) string {
	switch status {
	case "settlement", "capture":
		return "success"
	case "pending":
		return "pending"
	default:
		return "failed"
	}
}

func getPaymentID(payment *entity.Payment) int {
	if payment != nil {
		return payment.ID
	}
	return 0
}
