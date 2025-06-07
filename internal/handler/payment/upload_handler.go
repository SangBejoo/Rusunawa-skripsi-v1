package payment

import (
	"fmt"
	"net/http"
	"strconv"

	"go.elastic.co/apm/v2"
)

// HandleHTTPUpload handles receipt file uploads via HTTP
func (h *PaymentHandler) HandleHTTPUpload(w http.ResponseWriter, r *http.Request) {
	// Create a span for APM tracing
	tx := apm.TransactionFromContext(r.Context())
	ctx := apm.ContextWithTransaction(r.Context(), tx)
	span, ctx := apm.StartSpan(ctx, "handler.HandleHTTPUpload", "handler")
	defer span.End()

	// Parse the multipart form, 10MB max memory
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Get payment ID from form
	paymentIDStr := r.FormValue("payment_id")
	if paymentIDStr == "" {
		http.Error(w, "Payment ID is required", http.StatusBadRequest)
		return
	}

	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		http.Error(w, "Invalid payment ID", http.StatusBadRequest)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Get the file from form data
	file, handler, err := r.FormFile("receipt")
	if err != nil {
		http.Error(w, "Failed to get receipt file: "+err.Error(), http.StatusBadRequest)
		apm.CaptureError(ctx, err).Send()
		return
	}
	defer file.Close()

	// Read the file content
	// (Removed unused fileBytes variable)

	// Pass the multipart file handler directly to the upload method
	// Fixed: Pass the handler instead of trying to create it from fileBytes
	payment, err := h.uploadUsecase.UploadPaymentReceipt(
		ctx,
		paymentID,
		handler, // Use the handler directly
		0,       // Default uploadedByID as 0 if not provided
	)

	if err != nil {
		http.Error(w, "Failed to process receipt: "+err.Error(), http.StatusInternalServerError)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Return success JSON response using payment.PaymentID
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"success","message":"Receipt uploaded successfully","payment_id":%d}`, payment.PaymentID)
}


