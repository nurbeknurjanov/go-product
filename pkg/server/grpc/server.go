package grpc

import (
	"context"
	"errors"
	"fmt"
	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"net"
	"net/http"
	"time"
)

type GrpcServer struct {
	grpcServer *grpc.Server
	httpServer *http.Server
	port       string
	logger     *logrus.Entry
}

func NewGrpcServer(params Params) *GrpcServer {
	grpcServer := grpc.NewServer()

	for _, h := range params.Handlers {
		h.Register(grpcServer)
	}

	// оборачиваем grpcServer для gRPC-Web
	wrappedGrpc := grpcweb.WrapServer(grpcServer,
		grpcweb.WithOriginFunc(func(origin string) bool {
			// return origin == "http://localhost:3000"
			return true
		}),
	)
	httpServer := &http.Server{
		Addr: ":" + params.WebPort,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if wrappedGrpc.IsGrpcWebRequest(r) || wrappedGrpc.IsAcceptableGrpcCorsRequest(r) {
				wrappedGrpc.ServeHTTP(w, r)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		}),
	}

	return &GrpcServer{
		grpcServer: grpcServer,
		httpServer: httpServer,
		port:       params.Port,
		logger:     params.Logger,
	}
}

func (s *GrpcServer) Start(ctx context.Context) error {
	listen, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("grpc connecting to port : %w", err)
	}

	quit := make(chan error, 1) //1 позволяет без блока вводить одно значение, если было бы 0,
	//пришлось бы заблочиться и слушать сперва канал который слушает
	//defer close(quit) вот сюда прям нельзя писать, иначе в этот канал не может горутина записать, дефер сработает до них
	go func() {
		defer s.logger.Info("stop grpc server on http://localhost:" + s.port)
		s.logger.Info("start grpc server on http://localhost:" + s.port)

		if err := s.grpcServer.Serve(listen); err != nil {
			quit <- fmt.Errorf("failed to start grpc server: %w", err)
		}
		//close(quit) //необязательно
	}()

	select {
	case err := <-quit:
		// сюда попадет и вернется ошибка только если сервер не стартанет
		// если через контекст внешний, то упадет на второй case
		return fmt.Errorf("grpc server caused error: %w", err)
	case <-ctx.Done(): //отменили снаружи
		gracefulDone := make(chan struct{}) //1 не нужен, потому что сигнал джелаем через закрытие, а не через писание
		go func() {
			defer close(gracefulDone)
			s.grpcServer.GracefulStop() //и тут зависнем немного
		}()

		select {
		case <-gracefulDone:
			if errors.Is(ctx.Err(), context.Canceled) { //сами отменили
				return nil
			}
			return fmt.Errorf("ctx err grpc server: %w", ctx.Err())
		case <-time.After(shutdownTimeout):
			s.grpcServer.Stop()
			return fmt.Errorf("grpc graceful failed: %w, ctx: %w", errors.New("can't graceful shutdown"), ctx.Err())
		}
	}
}

func (s *GrpcServer) StartWeb(ctx context.Context) error {
	ctxTimeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	ctxExit, exit := context.WithCancelCause(ctx)
	go func() {
		defer s.logger.Info("stop grpc-web server on http://localhost:" + s.httpServer.Addr)
		s.logger.Info("start grpc-web server on http://localhost:" + s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			exit(fmt.Errorf("failed to start grpc-web server on http://localhost: %w", err))
		}
	}()

	select {
	case <-ctxExit.Done():
		//после отмены внешнего контекста, первая горутина вызовет ошибку, но ошибка сюда не попадет
		//потому что селект уже провалился во второй кейс, а фора нет
		if err := s.httpServer.Shutdown(ctxTimeout); err != nil {
			return fmt.Errorf("shutdown: %w, http server: %w", err, ctxExit.Err())
		}
		return fmt.Errorf("http server caused error: %w", ctxExit.Err())
	case <-ctx.Done():
		if err := s.httpServer.Shutdown(ctxTimeout); err != nil {
			return fmt.Errorf("shutdown: %w, ctx: %w", err, ctx.Err())
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil
		}
		return fmt.Errorf("ctx err grpc-web server: %w", ctx.Err())
	}
}
