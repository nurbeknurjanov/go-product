package grpc

import (
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

type Handler interface {
	Register(*grpc.Server)
}

type Params struct {
	Port     string
	WebPort  string
	Handlers []Handler
	Logger   *logrus.Entry
}
