package common

import (
	//commonv1 "github.com/nurbeknurjanov/go-product-proto/gen/common"
	//v2 в пути нет потому что относительная генерация была
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/nurbeknurjanov/go-product-proto/gen/common/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net/http"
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

	// 2) HTTP gateway на :3012 — проксирует в gRPC :3010
	ctx := context.Background()
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := commonv1.RegisterCommonServiceHandlerFromEndpoint(ctx, mux, "localhost:3010", opts); err != nil {
		log.Fatal(err)
	}

	go func() {
		log.Println("HTTP on :3012")
		log.Fatal(http.ListenAndServe(":3012", mux))
	}()
}
