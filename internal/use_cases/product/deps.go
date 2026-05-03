package product

import (
	"context"
	"github.com/nurbeknurjanov/go-product/internal/adapters/file"
	"github.com/nurbeknurjanov/go-product/internal/adapters/product"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
)

type Params struct {
	ProductRepo IProductRepository
	FileRepo    IFileRepository
	Transaction *db_postgres.Transaction
	RedisClient db_redis.CacheInterface
}

type IProductRepository interface {
	Create(ctx context.Context, m *domains.Product) error
	Get(ctx context.Context, ID int) (*domains.Product, error)
	Update(ctx context.Context, m *domains.Product, i *product.ProductInputOptional) error
	Delete(ctx context.Context, m *domains.Product) error
	List(ctx context.Context, f *product.ProductFilter, sort *db.Sort, pagination *db.PaginationRequest) ([]*domains.Product, error)
	Count(ctx context.Context, f *product.ProductFilter) (int, error)
}

type IFileRepository interface {
	List(ctx context.Context, f *file.FileFilter, sort *db.Sort, pagination *db.PaginationRequest) ([]*domains.File, error)
	Create(ctx context.Context, d *domains.File) error
	Delete(ctx context.Context, m *domains.File) error
}
