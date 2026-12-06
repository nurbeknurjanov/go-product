package common

import (
	//commonv1 "github.com/nurbeknurjanov/go-product-proto/gen/common"
	//v2 в пути нет потому что относительная генерация была
	"context"
	"fmt"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/nurbeknurjanov/go-product-proto/gen/common/v1"
	"google.golang.org/grpc"
)

type CommonGrpcHandler struct {
	commonv1.UnimplementedCommonServiceServer
}

var _ commonv1.CommonServiceServer = (*CommonGrpcHandler)(nil)

func NewCommonGrpcHandler() *CommonGrpcHandler {
	return &CommonGrpcHandler{}
}

func (h *CommonGrpcHandler) Register(ctx context.Context, grpcServer *grpc.Server, grpcPort string, mux *runtime.ServeMux, opts []grpc.DialOption) error {
	commonv1.RegisterCommonServiceServer(grpcServer, h)

	if err := commonv1.RegisterCommonServiceHandlerFromEndpoint(ctx, mux, "localhost:"+grpcPort, opts); err != nil {
		return fmt.Errorf("register grpc gateway: %w", err)
	}
	return nil
}
