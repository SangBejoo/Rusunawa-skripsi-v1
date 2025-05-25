package dependency

import (
	"time"

	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/util"
	"google.golang.org/grpc"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	authHandler "github.com/SangBejoo/Rusunawa/internal/handler/auth"
	baseHandler "github.com/SangBejoo/Rusunawa/internal/handler/base"
	documentHandler "github.com/SangBejoo/Rusunawa/internal/handler/document"
	tenantHandler "github.com/SangBejoo/Rusunawa/internal/handler/penyewa"
	roomHandler "github.com/SangBejoo/Rusunawa/internal/handler/room"
	userHandler "github.com/SangBejoo/Rusunawa/internal/handler/user"
	authRepo "github.com/SangBejoo/Rusunawa/internal/repository/auth"
	documentRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	roomRepo "github.com/SangBejoo/Rusunawa/internal/repository/room"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
	authUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/auth"
	documentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/document"
	tenantUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/penyewa"
	roomUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/room"
	userUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/user"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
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

	// Initialize JWT manager
	jwtSecret := util.GetEnv("JWT_SECRET", "default-super-secret-key")
	jwtDuration := util.GetEnv("JWT_DURATION_HOURS", 24)
	jwtManager := jwt.NewJWTManager(jwtSecret, time.Duration(jwtDuration)*time.Hour)

	// Initialize usecases
	authUc := authUsecase.NewAuthUsecase(userRepository, authRepository, jwtManager)
	userUc := userUsecase.NewUserUsecase(userRepository)
	tenantUc := tenantUsecase.NewTenantUsecase(tenantRepository)
	tenantAuthUc := tenantUsecase.NewTenantAuthUsecase(tenantRepository, tenantAuthRepository, jwtManager)
	documentUc := documentUsecase.NewDocumentUsecase(documentRepository, tenantRepository, policyRepository)
	policyUc := documentUsecase.NewPolicyUsecase(policyRepository, tenantRepository)
	roomUc := roomUsecase.NewRoomUsecase(roomRepository, roomAvailabilityRepository)

	// Initialize handlers
	baseServer := baseHandler.NewBaseHandler()
	authServer := authHandler.NewAuthHandler(authUc)
	userServer := userHandler.NewUserHandler(userUc)
	tenantServer := tenantHandler.NewTenantHandler(tenantUc)
	tenantAuthServer := tenantHandler.NewTenantAuthHandler(tenantAuthUc)
	documentServer := documentHandler.NewDocumentHandler(documentUc, policyUc)
	roomServer := roomHandler.NewRoomHandler(roomUc)

	// Register services
	base.RegisterBaseServer(server, baseServer)
	base.RegisterAuthServer(server, authServer)
	base.RegisterUserServiceServer(server, userServer)
	base.RegisterTenantAuthServer(server, tenantAuthServer)
	base.RegisterTenantServiceServer(server, tenantServer)
	base.RegisterTenantDocumentServiceServer(server, documentServer)
	base.RegisterRoomServiceServer(server, roomServer)
}
