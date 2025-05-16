package dependency

import (
	"time"

	"github.com/SangBejoo/Rusunawa/init/infra"
	"github.com/SangBejoo/Rusunawa/util"
	"google.golang.org/grpc"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	authHandler "github.com/SangBejoo/Rusunawa/internal/handler/auth"
	baseHandler "github.com/SangBejoo/Rusunawa/internal/handler/base"
	userHandler "github.com/SangBejoo/Rusunawa/internal/handler/user"
	authRepo "github.com/SangBejoo/Rusunawa/internal/repository/auth"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
	authUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/auth"
	userUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/user"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
)

func InitGrpcDependency(server *grpc.Server, repo infra.Repository) {
	// Initialize repositories
	userRepository := userRepo.NewUserRepository(repo.DB)
	authRepository := authRepo.NewAuthRepository(repo.DB)

	// Initialize JWT manager
	jwtSecret := util.GetEnv("JWT_SECRET", "default-super-secret-key")
	jwtDuration := util.GetEnv("JWT_DURATION_HOURS", 24)
	jwtManager := jwt.NewJWTManager(jwtSecret, time.Duration(jwtDuration)*time.Hour)

	// Initialize usecases
	authUc := authUsecase.NewAuthUsecase(userRepository, authRepository, jwtManager)
	userUc := userUsecase.NewUserUsecase(userRepository)

	// Initialize handlers
	baseServer := baseHandler.NewBaseHandler()
	authServer := authHandler.NewAuthHandler(authUc)
	userServer := userHandler.NewUserHandler(userUc)

	// Register services
	base.RegisterBaseServer(server, baseServer)
	base.RegisterAuthServer(server, authServer)
	base.RegisterUserServiceServer(server, userServer)
}
