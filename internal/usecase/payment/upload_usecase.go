package usecase

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// UploadPaymentReceipt handles the upload of payment receipts for manual payments
func (u *PaymentUsecase) UploadPaymentReceipt(ctx context.Context, paymentID int, file *multipart.FileHeader) error {
	// Get the payment to verify it exists and check its status
	payment, err := u.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}

	// Validate payment method is manual
	if payment.PaymentMethod != "manual_upload" {
		return errors.New("receipt upload only available for manual payments")
	}

	// Validate payment status
	if payment.Status != entity.PaymentStatusPending {
		return errors.New("can only upload receipt for pending payments")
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
		return errors.New("invalid file type, only JPG, PNG, and PDF are allowed")
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return errors.New("file too large, maximum size is 5MB")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Read file content
	fileContent, err := ioutil.ReadAll(src)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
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

	// Save receipt to database
	err = u.paymentRepo.SavePaymentReceipt(ctx, paymentID, fileContent, receiptID, fileType)
	if err != nil {
		return fmt.Errorf("failed to save receipt: %w", err)
	}

	// Update payment status to waiting for approval
	err = u.paymentRepo.UpdateStatus(ctx, paymentID, entity.PaymentStatusWaitingApproval, nil)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	return nil
}
