package product

import (
	"context"
	"github.com/nurbeknurjanov/go-product-proto/gen/product"
	productHttp "github.com/nurbeknurjanov/go-product/internal/controllers/http/product"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *ProductGrpcHandler) Create(ctx context.Context, req *product.CreateRequest) (*product.Product, error) {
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

func (h *ProductGrpcHandler) Get(ctx context.Context, req *product.GetRequest) (*product.Product, error) {
	ID := int(req.Id)
	m, err := h.productSvc.Get(ctx, ID)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	res := toProto(m)
	return res, nil
}

func (h *ProductGrpcHandler) Update(ctx context.Context, req *product.UpdateRequest) (*product.Product, error) {
	i := toInputOptional(req)

	if err := productHttp.ValidateInputOptional(ctx, i); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	m, err := h.productSvc.Get(ctx, 9)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.productSvc.Update(ctx, m, i); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return toProto(m), nil
}

func (h *ProductGrpcHandler) Delete(ctx context.Context, req *product.DeleteRequest) (*product.Product, error) {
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
