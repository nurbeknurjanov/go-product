package file

import (
	"context"
	"github.com/nurbeknurjanov/go-product/internal/adapters/file"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
)

type Params struct {
	FileRepo    IFileRepository
	Transaction *db_postgres.Transaction
	RedisClient db_redis.CacheInterface
}

type IFileRepository interface {
	Create(ctx context.Context, d *domains.File) error
	Get(ctx context.Context, ID int) (*domains.File, error)
	Delete(ctx context.Context, m *domains.File) error
	List(ctx context.Context, f *file.FileFilter, sort *db.Sort, pagination *db.PaginationRequest) ([]*domains.File, error)
	Count(ctx context.Context, f *file.FileFilter) (int, error)

	FindOne(ctx context.Context, f *file.FileFilter) (*domains.File, error)
}
