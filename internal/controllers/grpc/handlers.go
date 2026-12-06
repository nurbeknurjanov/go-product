package grpc

import (
	"github.com/nurbeknurjanov/go-product/internal/controllers/grpc/common"
	"github.com/nurbeknurjanov/go-product/internal/controllers/grpc/file"
	"github.com/nurbeknurjanov/go-product/internal/controllers/grpc/product"
	"github.com/nurbeknurjanov/go-product/internal/use_cases"
	grpcServer "github.com/nurbeknurjanov/go-product/pkg/server/grpc"
)

type Params struct {
	Services *use_cases.Services
}

func NewGrpcHandlers(params Params) []grpcServer.Handler {
	helloHandler := product.NewProductGrpcHandler(product.Params{ProductService: params.Services.ProductSvc})
	commonHandler := common.NewCommonGrpcHandler()
	fileHandler := file.NewFileGrpcHandler()
	return []grpcServer.Handler{helloHandler, commonHandler, fileHandler}
}
