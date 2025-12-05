package dependency

import (
	"context"
	"fmt"
	"net/http"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/init/config"
	"github.com/SangBejoo/Rusunawa/init/infra"
	internalConfig "github.com/SangBejoo/Rusunawa/internal/config"
	paymentHandler "github.com/SangBejoo/Rusunawa/internal/handler/payment"
	websocketHandler "github.com/SangBejoo/Rusunawa/internal/handler/websocket"
	analyticsRepo "github.com/SangBejoo/Rusunawa/internal/repository/analytics"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	aiAnalyticsService "github.com/SangBejoo/Rusunawa/internal/service/ai_analytics"
	analyticsUseCase "github.com/SangBejoo/Rusunawa/internal/usecase/analytics"
	paymentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/payment"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
	"github.com/SangBejoo/Rusunawa/internal/utils/midtrans"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func InitRestGatewayDependency(mux *runtime.ServeMux, opts []grpc.DialOption, ctx context.Context, cfg config.Main) {
	port := fmt.Sprintf(":%d", cfg.GrpcServer.Port)

	// Register base service
	base.RegisterBaseHandlerFromEndpoint(ctx, mux, port, opts)

	// Register auth service
	base.RegisterAuthHandlerFromEndpoint(ctx, mux, port, opts)

	// Register user service
	base.RegisterUserServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register tenant auth service
	base.RegisterTenantAuthHandlerFromEndpoint(ctx, mux, port, opts)

	// Register tenant service
	base.RegisterTenantServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register tenant document service
	base.RegisterTenantDocumentServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register room service
	base.RegisterRoomServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register booking service
	base.RegisterBookingServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register simplified payment service (includes Midtrans functionality)
	base.RegisterPaymentServiceHandlerFromEndpoint(ctx, mux, port, opts) // Register issue service
	base.RegisterIssueServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register analytics service
	base.RegisterAnalyticsHandlerFromEndpoint(ctx, mux, port, opts)

	// Register AI analytics service
	base.RegisterAIAnalyticsHandlerFromEndpoint(ctx, mux, port, opts)

	// Register notification service
	base.RegisterNotificationServiceHandlerFromEndpoint(ctx, mux, port, opts)
}

// RegisterMidtransCallbackRoute registers HTTP callback endpoint for Midtrans
func RegisterMidtransCallbackRoute(httpMux *http.ServeMux, cfg config.Main, repo infra.Repository) {
	// Setup Midtrans configuration
	midtransConfig := &internalConfig.MidtransConfig{}
	midtransConfig.LoadFromEnv()

	// Create Midtrans client
	midtransClient := midtrans.NewMidtransClient(midtransConfig)
	// Initialize all required repositories (following the same pattern as grpc.go)
	paymentRepository := paymentRepo.NewSQLPaymentRepository(repo.DB)
	invoiceRepository := paymentRepo.NewSQLInvoiceRepository(repo.DB)
	midtransRepository := paymentRepo.NewSQLMidtransRepository(repo.DB)

	// Initialize additional repositories needed for PaymentUseCase
	bookingRepository := bookingRepo.NewBookingRepository(repo.DB)
	tenantRepository := tenantRepo.NewTenantRepository(repo.DB)
	roomRepository := roomRepo.NewRoomRepository(repo.DB)
	roomAvailabilityRepository := roomRepo.NewRoomAvailabilityRepository(repo.DB)

	// Initialize room usecase
	roomUc := roomUsecase.NewRoomUsecase(roomRepository, bookingRepository, roomAvailabilityRepository)

	// Initialize payment usecase with all required parameters
	paymentUsecase := paymentUsecase.NewPaymentUseCase(
		paymentRepository,
		invoiceRepository,
		midtransRepository,
		midtransClient,
		bookingRepository,
		tenantRepository,
		roomUc,
	)

	// Create webhook middleware
	webhookMiddleware := paymentHandler.NewMidtransWebhookMiddleware(paymentUsecase, midtransClient, true)

	// Create Midtrans HTTP handler
	midtransHTTPHandler := paymentHandler.NewMidtransHTTPHandler(paymentUsecase, midtransClient)
	
	// Wrapper to handle both POST (webhook) and GET (browser redirect) on same endpoint
	callbackWrapper := func(w http.ResponseWriter, r *http.Request) {
		// Add CORS headers for browser requests
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		switch r.Method {
		case http.MethodPost:
			webhookMiddleware.HandleMidtransWebhook(w, r)
		case http.MethodGet:
			webhookMiddleware.HandleMidtransCallback(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Method not allowed")
		}
	}
	
	// Register all Midtrans endpoints
	httpMux.HandleFunc("/v1/midtrans/callback", callbackWrapper)
	httpMux.HandleFunc("/v1/midtrans/snap-token", midtransHTTPHandler.HandleSnapTokenGeneration)
	
	// Health check endpoint for webhook configuration
	httpMux.HandleFunc("/v1/midtrans/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","webhook_url":"https://rusunawa-skripsi-v1-production.up.railway.app/v1/midtrans/callback"}`)
	})
}

// RegisterWebSocketRoutes registers WebSocket endpoints for streaming analytics
func RegisterWebSocketRoutes(httpMux *http.ServeMux, cfg config.Main, repo infra.Repository) {
	// Initialize analytics repository
	analyticsRepo := analyticsRepo.NewRepository(repo.DB)

	// Initialize analytics usecase
	analyticsUc := analyticsUseCase.NewUseCase(analyticsRepo)

	// Initialize AI analytics service
	aiService := aiAnalyticsService.NewService(analyticsUc)

	// Create WebSocket handler
	wsHandler := websocketHandler.NewAnalyticsWebSocketHandler(aiService)

	// Register WebSocket endpoints that actually exist
	httpMux.HandleFunc("/ws/analytics/overall-metrics", wsHandler.HandleOverallMetricsStream)
	httpMux.HandleFunc("/ws/analytics/daily-trends", wsHandler.HandleDailyTrendsStream)
	httpMux.HandleFunc("/ws/analytics/monthly-performance", wsHandler.HandleMonthlyPerformanceStream)
	httpMux.HandleFunc("/ws/analytics/revenue-patterns", wsHandler.HandleRevenuePatternsStream)
}
