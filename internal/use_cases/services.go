package use_cases

import (
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/nurbeknurjanov/go-product/internal/adapters"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/category"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/file"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/guest"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/product"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/profile"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/user"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
	"github.com/nurbeknurjanov/go-product/pkg/kafka"
	"github.com/nurbeknurjanov/go-product/pkg/smtp"
	"github.com/sirupsen/logrus"
)

type Params struct {
	Repositories *adapters.Repositories
	Mailer       *smtp.Mailer
	Logger       *logrus.Entry
	Producer     *kafka.Producer
	RedisClient  db_redis.CacheInterface
	ClickHouse   clickhouse.Conn
}

type Services struct {
	ProductSvc  *product.ProductService
	UserSvc     *user.UserService
	GuestSvc    *guest.GuestService
	ProfileSvc  *profile.ProfileService
	FileSvc     *file.FileService
	CategorySvc *category.CategoryService
}

func NewServices(params Params) *Services {
	productSvc := product.NewProductService(product.Params{
		ProductRepo: params.Repositories.ProductRepo,
		FileRepo:    params.Repositories.FileRepo,
		Transaction: params.Repositories.Transaction,
		RedisClient: params.RedisClient,
	})
	userSvc := user.NewUserService(user.Params{UserRepo: params.Repositories.UserRepo})
	guestSvc := guest.NewGuestService(guest.Params{
		UserRepo:   params.Repositories.UserRepo,
		Mailer:     params.Mailer,
		Logger:     params.Logger,
		Producer:   params.Producer,
		ClickHouse: params.ClickHouse,
	})
	profileSvc := profile.NewProfileService(profile.Params{UserRepo: params.Repositories.UserRepo})
	fileSvc := file.NewFileService(file.Params{
		FileRepo:    params.Repositories.FileRepo,
		Transaction: params.Repositories.Transaction,
		RedisClient: params.RedisClient,
	})
	categorySvc := category.NewCategoryService(category.Params{
		CategoryRepo: params.Repositories.CategoryRepo,
	})

	services := &Services{
		ProductSvc:  productSvc,
		UserSvc:     userSvc,
		GuestSvc:    guestSvc,
		ProfileSvc:  profileSvc,
		FileSvc:     fileSvc,
		CategorySvc: categorySvc,
	}
	return services
}
