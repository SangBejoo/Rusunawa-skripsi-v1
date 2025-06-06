package service

import (
	"context"
	"database/sql"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/handler/payment"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	usecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

// PaymentService manages payment operations
type PaymentService struct {
	db             *sql.DB
	config         *config.AppConfig
	paymentHandler *payment.PaymentHandler
}

// NewPaymentService creates a new payment service
func NewPaymentService(db *sql.DB, config *config.AppConfig) *PaymentService {
	// Initialize repositories
	paymentRepository := paymentRepo.NewPaymentRepository(db)
	invoiceRepository := paymentRepo.NewInvoiceRepository(db)
	bookingRepository := bookingRepo.NewBookingRepository(db)
	roomRepository := roomRepo.NewRoomRepository(db)

	// Initialize usecases with dependencies
	paymentUsecase := usecase.NewPaymentUsecase(
		paymentRepository,
		invoiceRepository,
		bookingRepository,
		roomRepository,
	)
	invoiceUsecase := usecase.NewInvoiceUsecase(invoiceRepository, bookingRepository)

	// Initialize handler
	paymentHandler := payment.NewPaymentHandler(invoiceUsecase, paymentUsecase)

	return &PaymentService{
		db:             db,
		config:         config,
		paymentHandler: paymentHandler,
	}
}

// RegisterGRPCService registers the payment service with a gRPC server
func (s *PaymentService) RegisterGRPCService(server *grpc.Server) {
	// Implementation depends on your proto definition
	// base.RegisterPaymentServiceServer(server, s.paymentHandler)
}

// RegisterHTTPHandlers registers the payment service with a gRPC-Gateway mux
func (s *PaymentService) RegisterHTTPHandlers(ctx context.Context, mux *runtime.ServeMux) error {
	// Create a context if not provided
	if ctx == nil {
		ctx = context.Background()
	}

	// Now call with the correct argument count
	return s.paymentHandler.RegisterHTTPHandlers(ctx, mux)
}

// GetPaymentHandler returns the payment handler for use in other services
func (s *PaymentService) GetPaymentHandler() *payment.PaymentHandler {
	return s.paymentHandler
}
