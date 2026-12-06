package main

import (
	"context"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/nurbeknurjanov/go-product/conf"
	_ "github.com/nurbeknurjanov/go-product/docs"
	"github.com/nurbeknurjanov/go-product/internal/adapters"
	"github.com/nurbeknurjanov/go-product/internal/controllers/grpc"
	"github.com/nurbeknurjanov/go-product/internal/controllers/http"
	"github.com/nurbeknurjanov/go-product/internal/controllers/kafka"
	"github.com/nurbeknurjanov/go-product/internal/use_cases"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_clickhouse"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_mongo"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
	grpc_client "github.com/nurbeknurjanov/go-product/pkg/grpc-client"
	"github.com/nurbeknurjanov/go-product/pkg/kafka"
	"github.com/nurbeknurjanov/go-product/pkg/log"
	_ "github.com/nurbeknurjanov/go-product/pkg/manual"
	"github.com/nurbeknurjanov/go-product/pkg/metrics"
	"github.com/nurbeknurjanov/go-product/pkg/otel"
	serverGrpc "github.com/nurbeknurjanov/go-product/pkg/server/grpc"
	serverHttp "github.com/nurbeknurjanov/go-product/pkg/server/http"
	"github.com/nurbeknurjanov/go-product/pkg/smtp"
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// @title Product API
// @version 1.0
// @description Product API
// @host localhost:3001
// @BasePath /
//BasePath /v1

// @securityDefinitions.apiKey AccessTokenHeaderName
// @in header
// @name Authorization

// @securityDefinitions.apiKey RefreshTokenHeaderName
// @in header
// @name RefreshToken

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctxSignal, cancelNotifyCtx := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer cancelNotifyCtx()
	// Канал для OS сигналов
	//sigChan := make(chan os.Signal, 1)
	//signal.Notify(sigChan, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	//sigChan <- os.Interrupt CTRL + C
	//sigChan <- syscall.SIGTERM сигнал от докеров
	//<-sigChan // ждём сигнал завершения, кстати все кто слушает этот сигнал,
	//все получат, так как отправится копия сигнала

	cfg, err := conf.ParseConfig(ctx)
	if err != nil {
		logrus.Errorf("parsing global configs: %s", err)
		return
	}

	if cfg.MetricsEnable {
		metrics.PrometheusInit()
	}

	logger := log.NewLogger(cfg.Log)

	if cfg.Otel.Enable {
		shutdownTracer, err := otel.NewOtel(ctx, otel.Params{
			ServiceName:  cfg.Otel.ServiceName,
			EndpointHost: cfg.Otel.EndpointHost,
			EndpointPort: cfg.Otel.EndpointPort,
			InstanceID:   cfg.Otel.InstanceID,
		})
		if err != nil {
			logger.Errorf("otel new tracer: %s", err)
			return
		}
		defer func() {
			//тут тоже виснет немного, он без cancel контекста сам сюда дойдет и выполнится и завершит себя
			ctxTimeout, cancelTimeoutCtx := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelTimeoutCtx()
			if err := shutdownTracer(ctxTimeout); err != nil {
				logger.Errorf("failed to shutdown tracer: %s", err)
			}
		}()
	}

	db, err := db_postgres.NewDbPostgres(cfg.Db)
	if err != nil {
		logger.WithField("payload", fmt.Sprintf("%#v", db)).Errorf("db connect: %s", err)
		return
	}
	defer db.Close()

	mongoDb, err := db_mongo.NewMongoDb(db_mongo.Config{
		Host: cfg.Mongo.Host, Port: cfg.Mongo.Port, Db: cfg.Mongo.Db,
		User: cfg.Mongo.User, Password: cfg.Mongo.Password,
	})
	if err != nil {
		logger.Errorf("mongo client create: %s", err)
		return
	}
	defer mongoDb.Disconnect(ctx)

	repositories := adapters.NewRepositories(adapters.Params{
		Db:      db,
		MongoDb: mongoDb,
	})

	mailer := smtp.NewMailer(cfg.SmtpMailer)

	producer, err := kafka.NewProducer([]string{
		cfg.Kafka.Host1,
		cfg.Kafka.Host2,
		cfg.Kafka.Host3,
	})
	if err != nil {
		logger.Errorf("producer create: %s", err)
		return
	}
	defer producer.Close()

	redisClient, err := db_redis.NewRedisClient(db_redis.Config{
		Enable: cfg.Redis.Enable, Host: cfg.Redis.Host, Port: cfg.Redis.Port,
	})
	if err != nil {
		logger.Errorf("redis client create: %s", err)
		return
	}

	clickHouseDb, err := db_clickhouse.NewClickHouseDb(db_clickhouse.Config{
		Host: cfg.ClickHouse.Host, Port: cfg.ClickHouse.Port, Db: cfg.ClickHouse.Db,
	})
	if err != nil {
		logger.Errorf("clickhouse client create: %s", err)
		return
	}

	services := use_cases.NewServices(use_cases.Params{
		Repositories: repositories,
		Mailer:       mailer,
		Logger:       logger,
		Producer:     producer,
		RedisClient:  redisClient,
		ClickHouse:   clickHouseDb,
	})

	grpcClientConn, err := grpc_client.NewGrpcClientConn(grpc_client.Params{Host: cfg.GrpcClient.Host, Port: cfg.GrpcClient.Port})
	if err != nil {
		logger.Errorf("grpc client: %s", err)
		return
	}

	httpHandlers := http.NewHttpHandlers(http.Params{Services: services, GrpcClientConn: grpcClientConn})
	router := http.NewChiRouter(httpHandlers)
	httpServer := serverHttp.NewHttpServer(serverHttp.Params{
		Handler: router,
		Port:    cfg.HttpServer.Port,
		Logger:  logger,
	})

	grpcHandlers := grpc.NewGrpcHandlers(grpc.Params{Services: services})
	grpcServer := serverGrpc.NewGrpcServer(ctx, serverGrpc.Params{
		Handlers: grpcHandlers,
		Port:     cfg.GrpcServer.Port,
		WebPort:  cfg.GrpcServer.WebPort,
		Logger:   logger,
	})

	consumer, err := kafka.NewConsumer(kafka.Params{
		Topic:         "my-topic",
		ConsumerGroup: "my-consumer-group",
		Handler:       kafka_handler.NewKafkaHandler(kafka_handler.Params{Logger: logger}),
		Addresses: []string{
			cfg.Kafka.Host1,
			cfg.Kafka.Host2,
			cfg.Kafka.Host3,
		},
		Logger: logger,
	})
	if err != nil {
		logger.Errorf("new consumer: %s", err)
		return
	}
	defer func() {
		if err := consumer.Stop(); err != nil {
			logger.Errorf("failed to stop consumer: %s", err)
		}
	}()

	wg := &sync.WaitGroup{}
	wg.Add(4)
	go func() {
		defer wg.Done()
		if err := consumer.Start(ctx); err != nil {
			logger.Errorf("error starting consumer: %s", err)
			cancel()
		}
	}()
	go func() {
		defer wg.Done()
		if err := grpcServer.Start(ctx); err != nil {
			logger.Errorf("error grpc starting server: %s", err)
			cancel()
		}
	}()

	go func() {
		defer wg.Done()
		if err := grpcServer.StartWeb(ctx); err != nil {
			logger.Errorf("error grpc-web starting server: %s", err)
			cancel()
		}
	}()
	go func() {
		defer wg.Done()
		if err := httpServer.Start(ctx); err != nil {
			logger.Errorf("error http starting server: %s", err)
			cancel()
		}
	}()

	logger.Infoln("Servers are running...")
	<-ctxSignal.Done() // может сработать из за глобального cancel,а может и от сигнала тоже,
	// если от сигнала то должны вызвать cancel чтоб повлияет на процессы все
	logger.Infoln("Shutting down servers...")
	cancel() //можно повторно вызвать

	wg.Wait()
}
