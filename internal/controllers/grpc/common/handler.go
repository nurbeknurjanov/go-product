package common

import (
	//commonv1 "github.com/nurbeknurjanov/go-product-proto/gen/common"
	//v2 в пути нет потому что относительная генерация была
	"github.com/nurbeknurjanov/go-product-proto/gen/common"
	"google.golang.org/grpc"
)

type CommonGrpcHandler struct {
	commonv1.UnimplementedCommonServiceServer
}

var _ commonv1.CommonServiceServer = (*CommonGrpcHandler)(nil)

func NewCommonGrpcHandler() *CommonGrpcHandler {
	return &CommonGrpcHandler{}
}

func (h *CommonGrpcHandler) Register(grpcServer *grpc.Server) {
	commonv1.RegisterCommonServiceServer(grpcServer, h)
}
