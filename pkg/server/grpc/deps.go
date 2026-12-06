package grpc

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

type Handler interface {
	Register(ctx context.Context, grpcServer *grpc.Server, grpcPort string, mux *runtime.ServeMux, opts []grpc.DialOption) error
}

type Params struct {
	Port     string
	WebPort  string
	Handlers []Handler
	Logger   *logrus.Entry
}
