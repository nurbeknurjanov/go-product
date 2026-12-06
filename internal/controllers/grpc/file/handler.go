package common

import (
	"context"
	"fmt"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	fileGrpc "github.com/nurbeknurjanov/go-product-proto/gen/file"
	"google.golang.org/grpc"
)

type FileGrpcHandler struct {
	fileGrpc.UnimplementedFileServiceServer
}

var _ fileGrpc.FileServiceServer = (*FileGrpcHandler)(nil)

func NewFileGrpcHandler() *FileGrpcHandler {
	return &FileGrpcHandler{}
}

func (h *FileGrpcHandler) Register(ctx context.Context, grpcServer *grpc.Server, grpcPort string, mux *runtime.ServeMux, opts []grpc.DialOption) error {
	fileGrpc.RegisterFileServiceServer(grpcServer, h)

	if err := fileGrpc.RegisterFileServiceHandlerFromEndpoint(ctx, mux, "localhost:"+grpcPort, opts); err != nil {
		return fmt.Errorf("register grpc gateway: %w", err)
	}
	return nil
}
