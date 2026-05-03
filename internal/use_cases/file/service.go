package file

import (
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
)

type FileService struct {
	fileRepo IFileRepository
	tx       *db_postgres.Transaction
	rdb      db_redis.CacheInterface
}

func NewFileService(params Params) *FileService {
	return &FileService{
		fileRepo: params.FileRepo,
		tx:       params.Transaction,
		rdb:      params.RedisClient,
	}
}
