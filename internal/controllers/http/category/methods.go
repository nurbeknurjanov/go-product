package category

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/schema"
	"github.com/nurbeknurjanov/go-product/internal/adapters/category"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
)

var decoder = schema.NewDecoder()

// Create
// @Summary CreateCategory
// @Tags categories
// @Description Create category
// @Accept json
// @Produce json
// @Param   inputBody body domains.Category true "body params"
// @Success 200 {object} domains.Category
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /category [post]
func (h *CategoryHttpHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := new(domains.Category)

		if err := json.NewDecoder(r.Body).Decode(m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateEntity(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.categorySvc.Create(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, m, http.StatusOK)
	}
}

// Get
// @Summary GetCategory
// @Tags categories
// @Description Get category
// @Accept json
// @Produce json
// @Param   id  path int true "ID of category" example(1)
// @Success 200 {object} domains.Category
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /category/{id} [get]
func (h *CategoryHttpHandler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		//id := r.URL.Query().Get("id")
		ID := chi.URLParam(r, "id")

		m, err := h.categorySvc.Get(ctx, ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Update
// @Summary UpdateCategory
// @Tags categories
// @Description Update category
// @Accept json
// @Produce json
// @Param   id        path int true "ID of category" example(1)
// @Param   inputBody body category.CategoryInputOptional true "body params"
// @Success 200 {object} domains.Category
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /category/{id} [put]
func (h *CategoryHttpHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		i := new(category.CategoryInputOptional)
		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateInputOptional(r.Context(), i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		ID := chi.URLParam(r, "id")

		m, err := h.categorySvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.categorySvc.Update(r.Context(), m, i); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Delete
// @Summary DeleteCategory
// @Tags categories
// @Description Delete category
// @Accept json
// @Produce json
// @Param   id  path int true "ID of category" example(1)
// @Success 200 {object} domains.Category
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /category/{id} [delete]
func (h *CategoryHttpHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ID := chi.URLParam(r, "id")

		m, err := h.categorySvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.categorySvc.Delete(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// List
// @Summary ListCategorys
// @Tags categories
// @Description List categorys
// @Accept json
// @Produce json
// @Param   pageNumber query int false "Page number" example(0)
// @Param   pageSize   query int false "Page size" example(12)
// @Param   id         query int false "ID"
// @Param   name       query string false "Name"
// @Param   description       query string false "Description"
// @Success 200     {object} db.List[domains.Category]
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500     {object} render.ErrorResponse
// @Router /category [get]
func (h *CategoryHttpHandler) List() http.HandlerFunc {
	_ = &db.List[*domains.Category]{}
	return func(w http.ResponseWriter, r *http.Request) {
		p := &db.PaginationRequest{PageSize: 12}
		s := &db.Sort{}
		f := &category.CategoryFilter{}

		decoder.IgnoreUnknownKeys(true)

		query := r.URL.Query()
		if err := decoder.Decode(p, query); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(s, query); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(f, query); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		response, err := h.categorySvc.List(r.Context(), f, s, p)
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, response, http.StatusOK)
	}
}
