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
		if r.Method == http.MethodPost {
			webhookMiddleware.HandleMidtransWebhook(w, r)
		} else if r.Method == http.MethodGet {
			webhookMiddleware.HandleMidtransCallback(w, r)
		} else {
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
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","webhook_url":"rusunawa-skripsi-v1-production.up.railway.app/v1/midtrans/callback"}`)
	})

	// Add tenant dashboard redirect endpoint
	httpMux.HandleFunc("/tenant/dashboard", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `
			<html>
			<head>
				<title>Tenant Dashboard</title>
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
						max-width: 600px;
						margin: 0 auto;
					}
					.btn {
						display: inline-block;
						padding: 12px 24px;
						margin: 10px;
						border: none;
						border-radius: 5px;
						cursor: pointer;
						text-decoration: none;
						font-size: 16px;
						background: #007bff;
						color: white;
						transition: background 0.3s;
					}
					.btn:hover {
						background: #0056b3;
					}
				</style>
			</head>
			<body>
				<div class="container">
					<h1>Welcome to Tenant Dashboard</h1>
					<p>Your payment has been processed successfully!</p>
					<p>You can now access your booking and payment information.</p>
					
					<div style="margin-top: 30px;">
						<a href="https://qtd9x9cp-3000.asse.devtunnels.ms/tenant/payments/history" class="btn" onclick="alert('Frontend integration needed')">View My Bookings</a>
						<a href="https://qtd9x9cp-3000.asse.devtunnels.ms/tenant/payments/history" class="btn" onclick="alert('Frontend integration needed')">Payment History</a>
					</div>
					
					<div style="margin-top: 20px; font-size: 14px; color: #666;">
						<p>Note: This is a placeholder page. Please integrate with your frontend application.</p>
					</div>
				</div>
			</body>
			</html>
		`)
	})
	// Add a simple test endpoint to debug routing
	httpMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok", "message": "Test endpoint working"}`))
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
