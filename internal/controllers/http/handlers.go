package http

import (
	grpcProduct "github.com/nurbeknurjanov/go-product-proto/gen/product"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/category"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/file"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/guest"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/hello"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/product"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/profile"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http/user"
	"github.com/nurbeknurjanov/go-product/internal/use_cases"
	"google.golang.org/grpc"
)

type Params struct {
	Services       *use_cases.Services
	GrpcClientConn *grpc.ClientConn
}

type HttpHandlers struct {
	ProductHandler  *product.ProductHttpHandler
	UserHandler     *user.UserHttpHandler
	GuestHandler    *guest.GuestHttpHandler
	ProfileHandler  *profile.ProfileHttpHandler
	FileHandler     *file.FileHttpHandler
	HelloHandler    *hello.HelloHttpHandler
	CategoryHandler *category.CategoryHttpHandler
}

func NewHttpHandlers(params Params) *HttpHandlers {
	productGrpcClient := grpcProduct.NewProductsServiceClient(params.GrpcClientConn)

	return &HttpHandlers{
		ProductHandler: product.NewProductHttpHandler(product.Params{ProductService: params.Services.ProductSvc}),
		UserHandler:    user.NewUserHttpHandler(user.Params{UserService: params.Services.UserSvc}),
		GuestHandler: guest.NewGuestHttpHandler(guest.Params{
			GuestService: params.Services.GuestSvc,
			UserService:  params.Services.UserSvc,
		}),
		ProfileHandler: profile.NewProfileHttpHandler(profile.Params{
			ProfileService: params.Services.ProfileSvc,
			UserService:    params.Services.UserSvc,
		}),
		FileHandler: file.NewFileHttpHandler(file.Params{FileService: params.Services.FileSvc}),
		HelloHandler: hello.NewHelloHttpHandler(hello.Params{
			ProductsServiceClient: productGrpcClient,
			GuestService:          params.Services.GuestSvc,
		}),
		CategoryHandler: category.NewCategoryHttpHandler(category.Params{CategoryService: params.Services.CategorySvc}),
	}
}
