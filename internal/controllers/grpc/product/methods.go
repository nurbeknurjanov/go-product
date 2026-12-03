package product

import (
	"context"
	"fmt"
	"github.com/nurbeknurjanov/go-product-proto/gen/product"
	productAdapter "github.com/nurbeknurjanov/go-product/internal/adapters/product"
	productHttp "github.com/nurbeknurjanov/go-product/internal/controllers/http/product"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *ProductGrpcHandler) Create(ctx context.Context, req *product.CreateProductRequest) (*product.Product, error) {
	m := toEntity(req)

	if err := productHttp.ValidateEntity(ctx, m); err != nil {
		/*fields := map[string]string{
			"name":        "cannot be blank",
			"description": "cannot be blank",
		}
		jsonFields, _ := json.Marshal(fields)
		md := metadata.Pairs("fields", string(jsonFields))
		grpc.SendHeader(ctx, md)

		return nil, validateUser()*/
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.productSvc.Create(ctx, m); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return toProto(m), nil
}

func (h *ProductGrpcHandler) Get(ctx context.Context, req *product.GetProductRequest) (*product.Product, error) {
	ID := int(req.Id)
	m, err := h.productSvc.Get(ctx, ID)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	res := toProto(m)
	return res, nil
}

func (h *ProductGrpcHandler) Update(ctx context.Context, req *product.UpdateProductRequest) (*product.Product, error) {
	ID := int(req.Id)
	data := toInputOptional(req)

	if err := productHttp.ValidateInputOptional(ctx, data); err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Errorf("validate input data %w", err).Error())
	}

	m, err := h.productSvc.Get(ctx, ID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Errorf("get product id:%d %w", ID, err).Error())
	}

	if err := h.productSvc.Update(ctx, m, data); err != nil {
		return nil, status.Error(codes.Internal, fmt.Errorf("update product %w", err).Error())
	}

	return toProto(m), nil
}

func (h *ProductGrpcHandler) Delete(ctx context.Context, req *product.DeleteProductRequest) (*product.Product, error) {
	ID := int(req.Id)
	m, err := h.productSvc.Get(ctx, ID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.productSvc.Delete(ctx, m); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return toProto(m), nil
}

func (h *ProductGrpcHandler) List(ctx context.Context, req *product.ListProductsRequest) (*product.ListProductsResponse, error) {
	list := &product.ListProductsResponse{}
	models, err := h.productSvc.List(ctx, &productAdapter.ProductFilter{
		Name: req.Name,
	}, &db.Sort{}, &db.PaginationRequest{PageSize: 12})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	for _, m := range models.List {
		protoModel := toProto(m)
		list.Products = append(list.Products, protoModel)
	}
	return list, nil
}
