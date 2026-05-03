package hello

import (
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
)

func (h *HelloHttpHandler) Ping1() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		render.Text(w, "Pong1", http.StatusOK)
	}
}

func (h *HelloHttpHandler) Ping2() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var a *string
		render.Text(w, *a, http.StatusOK)
	}
}
