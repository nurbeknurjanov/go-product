package product

import (
	"context"
	grpcCommon "github.com/nurbeknurjanov/go-product-proto/gen/common"
	"google.golang.org/grpc"
)

type CommonGrpcHandler struct {
	grpcCommon.UnimplementedCommonServiceServer
}

var _ grpcCommon.CommonServiceServer = &CommonGrpcHandler{}

func NewCommonGrpcHandler() *CommonGrpcHandler {
	return &CommonGrpcHandler{}
}

func (h *CommonGrpcHandler) Register(grpcServer *grpc.Server) {
	grpcCommon.RegisterCommonServiceServer(grpcServer, h)
}

func (h *CommonGrpcHandler) GetHello(ctx context.Context, *emptypb.Empty) (*grpcCommon.HelloMessage, error) {
	return nil, nil
}
