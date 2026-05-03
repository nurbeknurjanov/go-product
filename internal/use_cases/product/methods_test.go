package product

import (
	"context"
	"github.com/nurbeknurjanov/go-product/conf"
	"github.com/nurbeknurjanov/go-product/internal/adapters"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/redis-client"
	"github.com/sirupsen/logrus"
	"os"
	"testing"
)

func TestGet(t *testing.T) {
	ctx := context.Background()
	testCases := []struct {
		name     string
		ID       int
		hasError bool
	}{
		{name: "Get existing product", ID: 1, hasError: false},
		//{name: "Get non existing product", ID: 100, hasError: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := productSvc.Get(ctx, tc.ID)
			_, _ = m, err
			/*assert.Equal(t, tc.hasError, err != nil)
			if err != nil {
				assert.Nil(t, m)
			} else {
				assert.NotNil(t, m)
			}*/
		})
	}

	/*t.Run("create", func(t *testing.T) {})
	t.Run("delete", func(t *testing.T) {})*/
}

var productSvc *ProductService

func TestMain(m *testing.M) {
	cfg, err := conf.ParseConfig(context.Background())
	if err != nil {
		logrus.Fatalf("parsing global configs: %s", err.Error())
	}

	testDB, teardown, err := db_postgres.NewDbPostgresTest(cfg.Db)
	if err != nil {
		logrus.Fatalf("db connect: %s", err.Error())
	}
	_ = teardown
	//defer teardown("products")

	repositories := adapters.NewRepositories(adapters.Params{Db: testDB})

	redisClient, err := db_redis.NewRedisClient(db_redis.Config{
		Enable: false,
	})

	productSvc = NewProductService(Params{
		ProductRepo: repositories.ProductRepo,
		FileRepo:    repositories.FileRepo,
		Transaction: repositories.Transaction,
		RedisClient: redisClient,
	})

	code := m.Run() //run current tests in this file

	testDB.Close()
	os.Exit(code)
}
