package dependency

import (
	"time"

	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/util"
	"google.golang.org/grpc"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/config"
	analyticsHandler "github.com/SangBejoo/Rusunawa/internal/handler/analytics"
	authHandler "github.com/SangBejoo/Rusunawa/internal/handler/auth"
	baseHandler "github.com/SangBejoo/Rusunawa/internal/handler/base"
	booking "github.com/SangBejoo/Rusunawa/internal/handler/booking"
	documentHandler "github.com/SangBejoo/Rusunawa/internal/handler/document"
	issueHandler "github.com/SangBejoo/Rusunawa/internal/handler/issue"
	midtransHandler "github.com/SangBejoo/Rusunawa/internal/handler/midtrans"
	notificationHandler "github.com/SangBejoo/Rusunawa/internal/handler/notification"
	paymentHandler "github.com/SangBejoo/Rusunawa/internal/handler/payment"
	tenantHandler "github.com/SangBejoo/Rusunawa/internal/handler/penyewa"
	roomHandler "github.com/SangBejoo/Rusunawa/internal/handler/room"
	userHandler "github.com/SangBejoo/Rusunawa/internal/handler/user"
	analyticsRepo "github.com/SangBejoo/Rusunawa/internal/repository/analytics"
	authRepo "github.com/SangBejoo/Rusunawa/internal/repository/auth"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	documentRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	issueRepo "github.com/SangBejoo/Rusunawa/internal/repository/issue"
	midtransRepo "github.com/SangBejoo/Rusunawa/internal/repository/midtrans"
	notificationRepo "github.com/SangBejoo/Rusunawa/internal/repository/notification"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
	analyticsUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/analytics"
	authUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/auth"
	bookingUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/booking"
	documentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/document"
	issueUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/issue"
	midtransUc "github.com/SangBejoo/Rusunawa/internal/usecase/midtrans"
	notificationUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/notification"
	paymentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	tenantUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/penyewa"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
	userUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/user"
	"github.com/SangBejoo/Rusunawa/internal/util/email"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

func InitGrpcDependency(server *grpc.Server, repo infra.Repository) {
	// Initialize repositories
	userRepository := userRepo.NewUserRepository(repo.DB)
	authRepository := authRepo.NewAuthRepository(repo.DB)
	tenantRepository := tenantRepo.NewTenantRepository(repo.DB)
	tenantAuthRepository := tenantRepo.NewTenantAuthRepository(repo.DB)
	documentRepository := documentRepo.NewDocumentRepository(repo.DB)
	policyRepository := documentRepo.NewPolicyRepository(repo.DB)
	roomRepository := roomRepo.NewRoomRepository(repo.DB)
	roomAvailabilityRepository := roomRepo.NewRoomAvailabilityRepository(repo.DB)
	bookingRepository := bookingRepo.NewBookingRepository(repo.DB)
	bookingApprovalRepository := bookingRepo.NewBookingApprovalRepository(repo.DB)
	invoiceRepository := paymentRepo.NewInvoiceRepository(repo.DB)
	issueRepository := issueRepo.NewIssueRepository(repo.DB)
	paymentRepository := paymentRepo.NewPaymentRepository(repo.DB)
	analyticsRepository := analyticsRepo.NewAnalyticsRepository(repo.DB)
	notificationRepository := notificationRepo.NewNotificationRepository(repo.DB)
	midtransPaymentLinkRepository := midtransRepo.NewMidtransPaymentLinkRepository(repo.DB)

	// Initialize JWT manager
	jwtSecret := util.GetEnv("JWT_SECRET", "default-super-secret-key")
	jwtDuration := util.GetEnv("JWT_DURATION_HOURS", 24)
	jwtManager := jwt.NewJWTManager(jwtSecret, time.Duration(jwtDuration)*time.Hour) // Initialize usecases
	authUc := authUsecase.NewAuthUsecase(userRepository, authRepository, jwtManager)
	userUc := userUsecase.NewUserUsecase(userRepository)
	tenantUc := tenantUsecase.NewTenantUsecase(tenantRepository)
	// Create email verification repository
	emailVerificationRepository := tenantRepo.NewEmailVerificationRepository(repo.DB)

	// Create email service config
	appConfig := config.NewAppConfig()
	appConfig.LoadFromEnv()

	// Create email service
	emailService := email.NewEmailService(email.Config{
		SMTPHost:     appConfig.Email.SMTPHost,
		SMTPPort:     appConfig.Email.SMTPPort,
		SMTPUsername: appConfig.Email.SMTPUsername,
		SMTPPassword: appConfig.Email.SMTPPassword,
		SenderName:   appConfig.Email.SenderName,
		SenderEmail:  appConfig.Email.SenderEmail,
	})

	// Create tenant email verification usecase
	tenantEmailVerificationUc := tenantUsecase.NewTenantEmailVerificationUsecase(
		tenantRepository,
		emailVerificationRepository,
		emailService,
		appConfig,
	)

	tenantAuthUc := tenantUsecase.NewTenantAuthUsecase(
		tenantRepository,
		tenantAuthRepository,
		emailVerificationRepository,
		jwtManager,
		emailService,
		appConfig,
	)

	documentUc := documentUsecase.NewDocumentUsecase(
		documentRepository,
		policyRepository,
		*tenantRepository, // Dereference to pass as value
		*userRepository,   // Dereference to pass as value
	)
	roomUc := roomUsecase.NewRoomUsecase(roomRepository, bookingRepository, roomAvailabilityRepository)

	bookingUc := bookingUsecase.NewBookingUsecase(
		bookingRepository,
		bookingApprovalRepository,
		roomUc,
		tenantRepository,
		paymentRepository, // Add the missing payment repository parameter
	)

	// TODO: Implement InvoiceUsecase properly or remove this reference
	// invoiceUc := paymentUsecase.NewInvoiceUsecase(invoiceRepository, bookingRepository, roomRepository, tenantRepository)

	issueUc := issueUsecase.NewIssueUsecase(issueRepository, tenantRepository, userRepository)
	// Initialize Midtrans configs and service
	midtransConfig := config.NewMidtransConfig()
	midtransConfig.LoadFromEnv()

	// Create Midtrans client
	snapClient := snap.Client{}
	snapClient.New(midtransConfig.ServerKey, midtrans.Sandbox)

	coreAPIClient := coreapi.Client{}
	coreAPIClient.New(midtransConfig.ServerKey, midtrans.Sandbox)

	if midtransConfig.Environment == "production" {
		snapClient.New(midtransConfig.ServerKey, midtrans.Production)
		coreAPIClient.New(midtransConfig.ServerKey, midtrans.Production)
	}

	// Create a midtrans repository implementation
	midtransRepo := midtransRepo.NewMidtransRepository(repo.DB)

	// Initialize Midtrans usecase with proper dependencies
	midtransUc := midtransUc.NewMidtransUsecase(
		midtransRepo,
		midtransPaymentLinkRepository,
		paymentRepository, // This now implements entity.PaymentRepository correctly
		invoiceRepository,
		&snapClient,
		&coreAPIClient,
		midtransConfig)

	// Initialize payment usecase with correct parameters
	paymentUc := paymentUsecase.NewPaymentUsecase(
		paymentRepository, // This now implements entity.PaymentRepository correctly
		invoiceRepository,
		bookingRepository,
		midtransUc)

	// TODO: Implement Webhook usecase properly
	/*
		webhookUc := paymentUsecase.NewWebhookUsecase(
			&paymentRepo.WebhookPaymentAdapter{Repository: paymentRepository},
			&paymentRepo.WebhookInvoiceAdapter{Repository: invoiceRepository},
		)
	*/
	analyticsUc := analyticsUsecase.NewAnalyticsUsecase(analyticsRepository)
	notificationUc := notificationUsecase.NewNotificationUsecase(notificationRepository, userRepository) // Initialize handlers
	baseServer := baseHandler.NewBaseHandler()
	authServer := authHandler.NewAuthHandler(authUc)
	userServer := userHandler.NewUserHandler(*userUc)
	tenantServer := tenantHandler.NewTenantHandler(*tenantUc)

	// Use both tenant auth and email verification usecases
	tenantAuthServer := tenantHandler.NewTenantAuthHandler(*tenantAuthUc, tenantEmailVerificationUc)
	documentServer := documentHandler.NewDocumentHandler(documentUc)
	roomServer := roomHandler.NewRoomHandler(*roomUc)
	bookingServer := booking.NewBookingHandler(bookingUc)
	paymentServer := paymentHandler.NewPaymentHandler(paymentUc)
	issueServer := issueHandler.NewIssueHandler(issueUc)
	analyticsServer := analyticsHandler.NewAnalyticsHandler(analyticsUc)
	notificationServer := notificationHandler.NewNotificationHandler(notificationUc)

	// Create adapters for handlers that need the embedded unimplemented servers
	userServiceAdapter := userHandler.NewUserServiceAdapter(userServer)
	roomServiceAdapter := roomHandler.NewRoomServiceAdapter(roomServer)

	// Create a gRPC adapter for the payment handler
	paymentAdapter := paymentHandler.NewPaymentServiceAdapter(paymentServer)

	// Create the midtrans handler and adapter
	midtransHandlerInstance := midtransHandler.NewMidtransHandler(midtransUc)
	midtransAdapter := midtransHandler.NewMidtransServiceAdapter(midtransHandlerInstance)

	// Register services
	base.RegisterBaseServer(server, baseServer)
	base.RegisterAuthServer(server, authServer)
	base.RegisterUserServiceServer(server, userServiceAdapter)
	base.RegisterTenantAuthServer(server, tenantAuthServer)
	base.RegisterTenantServiceServer(server, tenantServer)
	base.RegisterTenantDocumentServiceServer(server, documentServer)
	base.RegisterRoomServiceServer(server, roomServiceAdapter)
	base.RegisterBookingServiceServer(server, bookingServer)
	base.RegisterPaymentServiceServer(server, paymentAdapter) // Register payment service with the adapter instead of HTTP handler
	base.RegisterIssueServiceServer(server, issueServer)
	base.RegisterAnalyticsServiceServer(server, analyticsServer)
	base.RegisterNotificationServiceServer(server, notificationServer)
	base.RegisterMidtransServiceServer(server, midtransAdapter)
}
