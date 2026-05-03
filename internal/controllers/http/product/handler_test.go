package product_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/conf"
	"github.com/nurbeknurjanov/go-product/internal/adapters"
	httpProduct "github.com/nurbeknurjanov/go-product/internal/controllers/http/product"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/internal/use_cases"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
	serverHttp "github.com/nurbeknurjanov/go-product/pkg/server/http"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestGet(t *testing.T) {
	testCases := []struct {
		name         string
		payload      string
		expectedCode int
	}{
		{
			name:         "get existing product",
			payload:      "1",
			expectedCode: 200,
		},
		{
			name:         "get non existing product",
			payload:      "100",
			expectedCode: 400,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			/*body := &bytes.Buffer{}
			json.NewEncoder(body).Encode(tc.payload)*/

			req, _ := http.NewRequest(http.MethodGet, "/product/"+tc.payload, nil)
			//req, _ := http.NewRequest(http.MethodGet, "/product", body)

			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedCode, rec.Code)
		})
	}
}

func TestCreate(t *testing.T) {
	testCases := []struct {
		name         string
		payload      *domains.Product
		expectedCode int
	}{
		{
			name:         "create product",
			payload:      &domains.Product{Name: "Alan"},
			expectedCode: 200,
		},
		{
			name:         "create product empty data",
			payload:      &domains.Product{Name: ""},
			expectedCode: 400,
		},
		{
			name:         "create product empty data",
			payload:      &domains.Product{},
			expectedCode: 400,
		},
		{
			name:         "create product empty data",
			payload:      nil,
			expectedCode: 400,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			body := &bytes.Buffer{}
			json.NewEncoder(body).Encode(tc.payload)

			//http.Get("")
			//resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
			req, _ := http.NewRequest(http.MethodPost, "/product", body)
			//req, _ := http.NewRequest(http.MethodGet, "/product", body)

			//client := &http.Client{Timeout: 10 * time.Second}
			//resp, err := client.Do(req)//resp.Body
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedCode, rec.Code)
		})
	}
}

var server *serverHttp.HttpServer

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
		Enable: cfg.Redis.Enable, Host: cfg.Redis.Host, Port: cfg.Redis.Port,
	})

	services := use_cases.NewServices(use_cases.Params{Repositories: repositories, RedisClient: redisClient})

	h := httpProduct.NewProductHttpHandler(httpProduct.Params{ProductService: services.ProductSvc})
	r := chi.NewRouter()
	h.Register(r)

	server = serverHttp.NewHttpServer(serverHttp.Params{Port: cfg.HttpServer.Port, Handler: r})

	code := m.Run() //run current tests in this file

	_ = testDB.Close()
	os.Exit(code)
}
