package payment

import (
	"database/sql"

	"github.com/SangBejoo/Rusunawa/internal/config"
	booking_repo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	payment_repo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
)

// ServiceFactory creates and manages payment service instances
type ServiceFactory struct {
	db              *sql.DB
	midtransConfig  *config.MidtransConfig
	appConfig       *config.AppConfig
	paymentRepo     payment_repo.PaymentRepository
	invoiceRepo     payment_repo.InvoiceRepository
	bookingRepo     booking_repo.BookingRepository
	midtransService MidtransService
	notificationSvc NotificationService
	unifiedService  *UnifiedPaymentService
}

// NewServiceFactory creates a new payment service factory
func NewServiceFactory(
	db *sql.DB,
	midtransConfig *config.MidtransConfig,
	appConfig *config.AppConfig,
	paymentRepo payment_repo.PaymentRepository,
	invoiceRepo payment_repo.InvoiceRepository,
	bookingRepo booking_repo.BookingRepository,
) *ServiceFactory {
	// Create concrete service implementations
	midtransService := NewMidtransServiceImpl(midtransConfig)
	notificationSvc := NewNotificationServiceImpl(
		true,  // emailEnabled
		false, // smsEnabled
		appConfig.Server.Host,
	)

	// Create unified payment service
	unifiedService := NewUnifiedPaymentService(
		db,
		paymentRepo,
		invoiceRepo,
		bookingRepo,
		midtransService,
		notificationSvc,
	)

	return &ServiceFactory{
		db:              db,
		midtransConfig:  midtransConfig,
		appConfig:       appConfig,
		paymentRepo:     paymentRepo,
		invoiceRepo:     invoiceRepo,
		bookingRepo:     bookingRepo,
		midtransService: midtransService,
		notificationSvc: notificationSvc,
		unifiedService:  unifiedService,
	}
}

// GetUnifiedPaymentService returns the unified payment service
func (f *ServiceFactory) GetUnifiedPaymentService() *UnifiedPaymentService {
	return f.unifiedService
}

// GetMidtransService returns the Midtrans service
func (f *ServiceFactory) GetMidtransService() MidtransService {
	return f.midtransService
}

// GetNotificationService returns the notification service
func (f *ServiceFactory) GetNotificationService() NotificationService {
	return f.notificationSvc
}

// GetPaymentRepo returns the payment repository
func (f *ServiceFactory) GetPaymentRepo() payment_repo.PaymentRepository {
	return f.paymentRepo
}

// GetInvoiceRepo returns the invoice repository
func (f *ServiceFactory) GetInvoiceRepo() payment_repo.InvoiceRepository {
	return f.invoiceRepo
}

// GetBookingRepo returns the booking repository
func (f *ServiceFactory) GetBookingRepo() booking_repo.BookingRepository {
	return f.bookingRepo
}

// Cleanup performs cleanup operations for all services
func (f *ServiceFactory) Cleanup() {
	// Add any cleanup logic for services
	// For now, just log
	// log.Println("Payment service factory cleanup completed")
}
