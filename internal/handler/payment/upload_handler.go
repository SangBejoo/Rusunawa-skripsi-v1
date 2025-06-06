package payment

import (
	"fmt"
	"io"
	"mime/multipart"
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
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file: "+err.Error(), http.StatusInternalServerError)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Get file type from the file extension or content type
	fileType := getFileType(handler)

	// Process the upload through the usecase
	payment, err := h.paymentUsecase.UploadManualPaymentReceipt(
		ctx,
		paymentID,
		fileBytes,
		fileType,
	)

	if err != nil {
		http.Error(w, "Failed to process receipt: "+err.Error(), http.StatusInternalServerError)
		apm.CaptureError(ctx, err).Send()
		return
	}

	// Return success JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"success","message":"Receipt uploaded successfully","payment_id":%d}`, payment.ID)
}

// Helper to determine file type from multipart.FileHeader
func getFileType(handler *multipart.FileHeader) string {
	// Try to get content type from header
	contentType := handler.Header.Get("Content-Type")
	if contentType != "" {
		return contentType
	}

	// Otherwise derive from filename extension
	filename := handler.Filename
	switch {
	case hasExtension(filename, ".jpg", ".jpeg"):
		return "image/jpeg"
	case hasExtension(filename, ".png"):
		return "image/png"
	case hasExtension(filename, ".pdf"):
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

// Helper to check file extension
func hasExtension(filename string, exts ...string) bool {
	for _, ext := range exts {
		if len(filename) >= len(ext) && filename[len(filename)-len(ext):] == ext {
			return true
		}
	}
	return false
}
