package dependency

import (
	"github.com/SangBejoo/Rusunawa/init/infra"
	"google.golang.org/grpc"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	baseGrpcServer "github.com/SangBejoo/Rusunawa/internal/handler/base"
)

func InitGrpcDependency(server *grpc.Server, repo infra.Repository) {
	baseServer := baseGrpcServer.NewBaseHandler()
	base.RegisterBaseServer(server, baseServer)
}
