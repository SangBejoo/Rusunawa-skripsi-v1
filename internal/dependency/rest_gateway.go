package dependency

import (
	"context"
	"fmt"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/init/config"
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

	// Register payment service
	base.RegisterPaymentServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register issue service
	base.RegisterIssueServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register analytics service
	base.RegisterAnalyticsServiceHandlerFromEndpoint(ctx, mux, port, opts)
	// Register notification service
	base.RegisterNotificationServiceHandlerFromEndpoint(ctx, mux, port, opts)

	// Register midtrans service with proper endpoint handlers
	base.RegisterMidtransServiceHandlerFromEndpoint(ctx, mux, port, opts)
}
