package product

import (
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

func (h *ProductGrpcHandler) Register(grpcServer *grpc.Server) {
	grpcProduct.RegisterProductsServiceServer(grpcServer, h)
}
