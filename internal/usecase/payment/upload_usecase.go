package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// UploadUsecase defines methods for file upload operations related to payments
type UploadUsecase interface {
	// This interface has been refactored and its methods moved to PaymentUsecase
	// It's kept for backward compatibility but could be merged into PaymentUsecase in future
}

// UploadPaymentReceipt handles the upload of payment receipts for manual payments
func (u *PaymentUsecase) UploadPaymentReceipt(ctx context.Context, paymentID int, file *multipart.FileHeader, uploadedByID int) (*entity.Payment, error) {
	// Get the payment to verify it exists and check its status
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Validate payment method is manual
	if payment.PaymentMethod != "manual_upload" {
		return nil, errors.New("receipt upload only available for manual payments")
	}

	// Validate payment status
	if payment.Status != string(entity.PaymentStatusPending) {
		return nil, errors.New("can only upload receipt for pending payments")
	}

	// Validate file type
	fileExt := strings.ToLower(filepath.Ext(file.Filename))
	allowedExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".pdf":  true,
	}

	if !allowedExtensions[fileExt] {
		return nil, errors.New("invalid file type, only JPG, PNG, and PDF are allowed")
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return nil, errors.New("file too large, maximum size is 5MB")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Read file content
	fileContent, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Generate receipt ID
	receiptID := fmt.Sprintf("RCPT-%d-%d", paymentID, time.Now().Unix())

	// Get file MIME type
	fileType := ""
	switch fileExt {
	case ".jpg", ".jpeg":
		fileType = "image/jpeg"
	case ".png":
		fileType = "image/png"
	case ".pdf":
		fileType = "application/pdf"
	}

	// Save receipt to database - use SavePaymentReceipt instead of SavePaymentReceiptWithUploader
	err = u.paymentRepo.SavePaymentReceipt(ctx, paymentID, fileContent, receiptID, fileType)
	if err != nil {
		return nil, fmt.Errorf("failed to save receipt: %w", err)
	}

	// Update payment status to waiting for approval
	err = u.paymentRepo.UpdateStatus(ctx, paymentID, "waiting_approval", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// Return the updated payment
	updatedPayment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}
