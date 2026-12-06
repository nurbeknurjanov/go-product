package product

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	grpcProduct "github.com/nurbeknurjanov/go-product-proto/gen/product"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/product"
	"google.golang.org/grpc"
)

type ProductGrpcHandler struct {
	grpcProduct.UnimplementedProductsServiceServer
	productSvc *product.ProductService
}

var _ grpcProduct.ProductsServiceServer = (*ProductGrpcHandler)(nil)

func NewProductGrpcHandler(params Params) *ProductGrpcHandler {
	return &ProductGrpcHandler{
		productSvc: params.ProductService,
	}
}

func (h *ProductGrpcHandler) Register(ctx context.Context, grpcServer *grpc.Server, grpcPort string, mux *runtime.ServeMux, opts []grpc.DialOption) error {
	grpcProduct.RegisterProductsServiceServer(grpcServer, h)
	return nil
}
