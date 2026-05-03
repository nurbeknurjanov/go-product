package hello

import (
	"github.com/nurbeknurjanov/go-product-proto/gen/product"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/guest"
)

type Params struct {
	ProductsServiceClient product.ProductsServiceClient
	GuestService          *guest.GuestService
}
