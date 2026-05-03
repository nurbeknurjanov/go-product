package http

import (
	"context"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
	"net/http"
	"time"
)

type HttpServer struct {
	httpServer *http.Server
	logger     *logrus.Entry
}

func NewHttpServer(params Params) *HttpServer {
	//router := http.NewServeMux()
	//router.HandleFunc("/hello", params.Handler.Hello())

	//http.HandleFunc("/hello", params.Handler.Hello2())
	//return http.ListenAndServe(":"+params.Port, nil)
	//return http.ListenAndServe(":"+params.Port, s.httpServer.Handler)

	router := params.Handler

	httpServer := &http.Server{
		Addr:              ":" + params.Port,
		Handler:           http.Handler(router),
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	return &HttpServer{
		httpServer: httpServer,
		logger:     params.Logger,
	}
}

func (s *HttpServer) ServeHTTP(w http.ResponseWriter, r *http.Request) { //для теста
	s.httpServer.Handler.ServeHTTP(w, r) //Handler is an interface
}

func (s *HttpServer) Start(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	//оба горутины слушают и контроллируют друг друга
	g.Go(func() error {
		defer s.logger.Info("stop http server on http://localhost:" + s.httpServer.Addr)
		s.logger.Info("start http server on http://localhost:" + s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { //listen ждет http.ErrServerClosed от второй горутины
			return fmt.Errorf("failed to start http server: %w", err) //вызовет неявно cancel контекста второй горутины
		}
		return nil
	})

	g.Go(func() error {
		<-ctx.Done() //ждет отмены от первой горутины выше, также как и от внешнего контекста

		ctxTimeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := s.httpServer.Shutdown(ctxTimeout); err != nil { //первая горутина отменится
			return fmt.Errorf("shutdown err: %w, ctx err: %w", err, ctx.Err())
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil // g.Wait()выйдет без ошибок
		} //обычно нил приходит
		return fmt.Errorf("ctx err http server: %w", ctx.Err())
	})

	//ждет все горутины полного завершения
	//общий контекст не отменит все горутины, они должны слушать сами контекст Done()
	//возвращает ПЕРВУЮ ошибку, но при этом ждет завершения всех горутин
	//например если ListenAndServe не стартанет, неявно cancel локального контекста через return err первой горутины, причина его отмены уже не важно
	//или же вернет общую отмену контекста, стоп ListenAndServe первой уже не важно, тем более там нормальное завершение
	return g.Wait()
}
