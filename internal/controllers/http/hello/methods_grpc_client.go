package hello

import (
	"github.com/go-chi/chi/v5"
	grpcProduct "github.com/nurbeknurjanov/go-product-proto/gen/product"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
	"strconv"
)

func (h *HelloHttpHandler) GetProductGrpcClient() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		response, err := h.pgc.Get(r.Context(), &grpcProduct.GetProductRequest{Id: int64(ID)})
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, response, http.StatusOK)
	}
}
