package http

import (
	"github.com/sirupsen/logrus"
	"net/http"
)

type Params struct {
	Port    string
	Handler http.Handler
	Logger  *logrus.Entry
}
