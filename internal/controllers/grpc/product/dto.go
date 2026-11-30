package product

import (
	"encoding/json"
	proto "github.com/nurbeknurjanov/go-product-proto/gen/product"
	protoProduct "github.com/nurbeknurjanov/go-product-proto/gen/product"
	productRepo "github.com/nurbeknurjanov/go-product/internal/adapters/product"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toEntity(req *proto.CreateProductRequest) *domains.Product {
	i := &domains.Product{
		Name:        req.Name,
		Description: req.Description,
	}
	return i
}

func toInputOptional(req *proto.UpdateProductRequest) *productRepo.ProductInputOptional {
	var RawDescription json.RawMessage

	if req.Description != nil {
		// превращаем string → JSON string
		jsonString, _ := json.Marshal(*req.Description)
		RawDescription = jsonString //то же самое, только с двойными кавычками
	}

	d := &productRepo.ProductInputOptional{
		Name:        req.Name,
		Description: RawDescription,
	}
	return d
}

func toProto(m *domains.Product) *protoProduct.Product {
	/*var desc *wrapperspb.StringValue

	if m.Description != nil {
		desc = wrapperspb.String(*m.Description)
	} else {
		desc = nil
	}*/

	p := &protoProduct.Product{
		Id:          int64(m.ID),
		Name:        m.Name,
		Description: m.Description,
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
	}
	return p
}

/*
func validateProto() error {
	var violations []*errdetails.BadRequest_FieldViolation

	violations = append(violations, &errdetails.BadRequest_FieldViolation{
		Field:       "name",
		Description: "cannot be blank",
	})
	violations = append(violations, &errdetails.BadRequest_FieldViolation{
		Field:       "description",
		Description: "cannot be blank",
	})

	br := &errdetails.BadRequest{FieldViolations: violations}

	st := status.New(codes.InvalidArgument, "Following fields have wrong value")
	stWithDetails, _ := st.WithDetails(br)
	return stWithDetails.Err()

	//return status.Error(codes.InvalidArgument, "Bad request")
}
*/
