package common

import (
	grpcCommon "github.com/nurbeknurjanov/go-product-proto/gen/common"
	"google.golang.org/grpc"
)

type CommonGrpcHandler struct {
	grpcCommon.UnimplementedCommonServiceServer
}

var _ grpcCommon.CommonServiceServer = (*CommonGrpcHandler)(nil)

func NewCommonGrpcHandler() *CommonGrpcHandler {
	return &CommonGrpcHandler{}
}

func (h *CommonGrpcHandler) Register(grpcServer *grpc.Server) {
	grpcCommon.RegisterCommonServiceServer(grpcServer, h)
}
