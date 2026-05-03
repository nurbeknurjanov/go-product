package user

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/schema"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
	"strconv"
)

var decoder = schema.NewDecoder()

// Create
// @Summary CreateUser
// @Security AccessTokenHeaderName
// @Tags users
// @Description Create user
// @Accept json
// @Produce json
// @Param   inputBody body user.UserInput true "body params"
// @Success 200 {object} domains.User
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /user [post]
func (h *UserHttpHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		i := new(user.UserInput)

		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateInput(r.Context(), i, h.userSvc); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		m, err := h.userSvc.Create(r.Context(), i)
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, m, http.StatusOK)
	}
}

// Get
// @Summary GetUser
// @Security AccessTokenHeaderName
// @Tags users
// @Description Get user
// @Accept json
// @Produce json
// @Param   id  path int true "ID of user" example(1)
// @Success 200 {object} domains.User
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /user/{id} [get]
func (h *UserHttpHandler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.userSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Update
// @Summary UpdateUser
// @Security AccessTokenHeaderName
// @Tags users
// @Description Update user
// @Accept json
// @Produce json
// @Param   id        path int true "ID of user" example(1)
// @Param   inputBody body user.UserInputOptional true "body params"
// @Success 200 {object} domains.User
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /user/{id} [put]
func (h *UserHttpHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		i := new(user.UserInputOptional)
		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		if err := ValidateInputOptional(r.Context(), i, h.userSvc, ID); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		m, err := h.userSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.userSvc.Update(r.Context(), m, i); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Delete
// @Summary DeleteUser
// @Security AccessTokenHeaderName
// @Tags users
// @Description Delete user
// @Accept json
// @Produce json
// @Param   id  path int true "ID of user" example(1)
// @Success 200 {object} domains.User
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /user/{id} [delete]
func (h *UserHttpHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.userSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.userSvc.Delete(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// List
// @Summary ListUsers
// @Security AccessTokenHeaderName
// @Tags users
// @Description List users
// @Accept json
// @Produce json
// @Param   pageNumber query int    false "Page number"                   example(0)
// @Param   pageSize   query int    false "Page size"                     example(12)
// @Param   id         query int    false "ID"
// @Param   name       query string false "Name"
// @Param   sex        query int    false "Sex(Male=1, Female=2)"         Enums(1, 2)
// @Param   status     query string false "Status(Enabled=1, Disabled=0)" Enums(1, 2)
// @Success 200     {object} db.List[domains.User]
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500     {object} render.ErrorResponse
// @Router /user [get]
func (h *UserHttpHandler) List() http.HandlerFunc {
	_ = &db.List[*domains.User]{}
	_ = &domains.User{}
	return func(w http.ResponseWriter, r *http.Request) {
		p := &db.PaginationRequest{PageSize: 12}
		s := &db.Sort{}
		f := &user.UserFilter{}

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

		response, err := h.userSvc.List(r.Context(), f, s, p)
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, response, http.StatusOK)
	}
}

func (h *UserHttpHandler) UpdatePassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.userSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		i := new(user.UserPasswordInput)
		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidatePasswordInput(r.Context(), i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.userSvc.UpdatePassword(r.Context(), m, i); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}
