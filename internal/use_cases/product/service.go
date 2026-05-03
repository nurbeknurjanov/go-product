package product

import (
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
)

type ProductService struct {
	productRepo IProductRepository
	fileRepo    IFileRepository
	tx          *db_postgres.Transaction
	rdb         db_redis.CacheInterface
}

func NewProductService(params Params) *ProductService {
	return &ProductService{
		productRepo: params.ProductRepo,
		fileRepo:    params.FileRepo,
		tx:          params.Transaction,
		rdb:         params.RedisClient,
	}
}
