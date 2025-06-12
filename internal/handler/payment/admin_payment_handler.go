package payment

import (
	"context"
	"fmt"

	proto "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// AdminPaymentGRPCHandler implements admin-specific payment operations
type AdminPaymentGRPCHandler struct {
	proto.UnimplementedAdminPaymentServiceServer
	useCase         PaymentUseCase
	storageProvider StorageProvider
}

// NewAdminPaymentGRPCHandler creates a new admin payment handler
func NewAdminPaymentGRPCHandler(useCase PaymentUseCase, storageProvider StorageProvider) *AdminPaymentGRPCHandler {
	return &AdminPaymentGRPCHandler{
		useCase:         useCase,
		storageProvider: storageProvider,
	}
}

// GetPendingManualPayments retrieves all pending manual payments for admin review
func (h *AdminPaymentGRPCHandler) GetPendingManualPayments(ctx context.Context, req *proto.GetPendingManualPaymentsRequest) (*proto.GetPendingManualPaymentsResponse, error) {
	// Set default pagination
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// Get pending payments
	payments, total, err := h.useCase.GetPendingManualPayments(ctx, page, limit)
	if err != nil {
		return &proto.GetPendingManualPaymentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get pending payments: %v", err),
			},
		}, nil
	}

	// Convert to proto
	var protoPayments []*proto.Payment
	for _, pendingPayment := range payments {
		protoPayment := pendingPayment.Payment.ToProto()
		protoPayments = append(protoPayments, protoPayment)
	}

	return &proto.GetPendingManualPaymentsResponse{
		Payments:   protoPayments,
		TotalCount: int32(total),
		Page:       int32(page),
		Limit:      int32(limit),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Pending manual payments retrieved successfully",
		},
	}, nil
}

// VerifyManualPayment handles admin verification of manual payments
func (h *AdminPaymentGRPCHandler) VerifyManualPayment(ctx context.Context, req *proto.VerifyManualPaymentRequest) (*proto.VerifyManualPaymentResponse, error) {
	// Validate request
	if req.PaymentId <= 0 {
		return &proto.VerifyManualPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid payment ID",
			},
		}, nil
	}

	if req.VerifierId <= 0 {
		return &proto.VerifyManualPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid verifier ID",
			},
		}, nil
	}

	// Verify the payment
	payment, invoice, err := h.useCase.VerifyManualPayment(
		ctx,
		int(req.PaymentId),
		req.Approved,
		int(req.VerifierId),
		req.VerificationNotes,
	)
	if err != nil {
		return &proto.VerifyManualPaymentResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to verify payment: %v", err),
			},
		}, nil
	}

	// Build response
	var statusMsg string
	if req.Approved {
		statusMsg = "verified and approved"
	} else {
		statusMsg = "rejected"
	}

	response := &proto.VerifyManualPaymentResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Payment %s successfully", statusMsg),
		},
	}

	// Note: Remove Invoice field as it doesn't exist in proto
	// Include invoice data in status message instead
	if invoice != nil {
		response.Status.Message += fmt.Sprintf(" (Invoice %d updated)", invoice.ID)
	}

	return response, nil
}

// GetPaymentProofDetails retrieves detailed payment proof for admin review
func (h *AdminPaymentGRPCHandler) GetPaymentProofDetails(ctx context.Context, req *proto.GetPaymentProofDetailsRequest) (*proto.GetPaymentProofDetailsResponse, error) {
	if req.PaymentId <= 0 {
		return &proto.GetPaymentProofDetailsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid payment ID",
			},
		}, nil
	}

	// Get payment details
	payment, err := h.useCase.GetPayment(ctx, int(req.PaymentId))
	if err != nil {
		return &proto.GetPaymentProofDetailsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get payment: %v", err),
			},
		}, nil
	}

	// Get payment proof if exists
	var proofData []byte
	var proofMetadata *entity.PaymentProofMetadata

	if payment.Proof != nil {
		// Get proof metadata
		proofMetadata, err = h.useCase.GetPaymentProofMetadata(ctx, int(req.PaymentId))
		if err == nil && proofMetadata != nil {
			// Get actual proof image/file data
			if payment.Proof.FileURL != "" {
				proofData, err = h.storageProvider.GetFile(ctx, payment.Proof.FileURL)
				if err != nil {
					// Log error but don't fail the request
					fmt.Printf("Warning: Failed to get proof file: %v\n", err)
				}
			}
		}
	}

	// Build response
	response := &proto.GetPaymentProofDetailsResponse{
		Payment: payment.ToProto(),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Payment proof details retrieved successfully",
		},
	}

	// Add proof data if available
	if proofData != nil && len(proofData) > 0 {
		response.ProofData = proofData
		if proofMetadata != nil {
			response.ProofMetadata = &proto.PaymentProofMetadata{
				FileName:     proofMetadata.FileName,
				FileType:     proofMetadata.FileType,
				FileSize:     int32(len(proofData)),
				HasThumbnail: proofMetadata.HasThumbnail,
			}
		}
	}

	return response, nil
}

// GetManualPaymentStats provides statistics for admin dashboard
func (h *AdminPaymentGRPCHandler) GetManualPaymentStats(ctx context.Context, req *proto.GetManualPaymentStatsRequest) (*proto.GetManualPaymentStatsResponse, error) {
	// Get pending count using corrected method signature
	_, pendingCount, err := h.useCase.GetPayments(ctx, "pending", nil, nil, 1, 1)
	if err != nil {
		pendingCount = 0
	}

	// Get verified count (last 30 days)
	_, verifiedCount, err := h.useCase.GetPayments(ctx, "verified", nil, nil, 1, 1)
	if err != nil {
		verifiedCount = 0
	}

	// Get rejected count (last 30 days)
	_, rejectedCount, err := h.useCase.GetPayments(ctx, "failed", nil, nil, 1, 1)
	if err != nil {
		rejectedCount = 0
	}

	return &proto.GetManualPaymentStatsResponse{
		PendingCount:  int32(pendingCount),
		VerifiedCount: int32(verifiedCount),
		RejectedCount: int32(rejectedCount),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: "Manual payment statistics retrieved successfully",
		},
	}, nil
}

// BulkVerifyPayments allows admin to verify multiple payments at once
func (h *AdminPaymentGRPCHandler) BulkVerifyPayments(ctx context.Context, req *proto.BulkVerifyPaymentsRequest) (*proto.BulkVerifyPaymentsResponse, error) {
	if len(req.PaymentIds) == 0 {
		return &proto.BulkVerifyPaymentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "No payment IDs provided",
			},
		}, nil
	}

	if len(req.PaymentIds) > 50 {
		return &proto.BulkVerifyPaymentsResponse{
			Status: &proto.MessageStatusResponse{
				Status:  "error",
				Message: "Too many payments (max 50 at once)",
			},
		}, nil
	}

	var results []*proto.BulkVerifyResult
	successCount := 0
	failureCount := 0

	// Process each payment
	for _, paymentId := range req.PaymentIds {
		payment, invoice, err := h.useCase.VerifyManualPayment(
			ctx,
			int(paymentId),
			req.Approved,
			int(req.VerifierId),
			req.VerificationNotes,
		)

		result := &proto.BulkVerifyResult{
			PaymentId: paymentId,
		}

		if err != nil {
			result.Success = false
			result.ErrorMessage = err.Error()
			failureCount++
		} else {
			result.Success = true
			result.Payment = payment.ToProto()
			if invoice != nil {
				result.Invoice = invoice.ToProto()
			}
			successCount++
		}

		results = append(results, result)
	}

	return &proto.BulkVerifyPaymentsResponse{
		Results:      results,
		SuccessCount: int32(successCount),
		FailureCount: int32(failureCount),
		Status: &proto.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Bulk verification completed: %d success, %d failed", successCount, failureCount),
		},
	}, nil
}
