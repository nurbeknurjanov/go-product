package profile

import (
	"encoding/json"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/auth"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
)

// Profile
// @Summary GetProfile
// @Security AccessTokenHeaderName
// @Tags profile
// @Description Get profile
// @Accept json
// @Produce json
// @Success 200     {object} domains.User
// @Failure 401,403 {object} render.ErrorResponse
// @Failure 500     {object} render.ErrorResponse
// @Router /profile [get]
func (h *ProfileHttpHandler) Profile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := r.Context().Value(auth.UserCtx)

		render.JSON(w, m.(*domains.User), http.StatusOK)
	}
}

// UpdateMyProfile
// @Summary UpdateMyProfile
// @Security AccessTokenHeaderName
// @Tags profile
// @Description Update my profile
// @Accept json
// @Produce json
// @Param   inputBody body user.UserInputOptional true "body params"
// @Success 200     {object} domains.User
// @Failure 401,403 {object} render.ErrorResponse
// @Failure 422     {object} render.ErrorResponseWithFields
// @Failure 500     {object} render.ErrorResponse
// @Router /profile [post]
func (h *ProfileHttpHandler) UpdateMyProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		m := ctx.Value(auth.UserCtx).(*domains.User)

		i := new(user.UserInputOptional)
		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		i.Status = nil

		if err := ValidateMyProfileInputOptional(r.Context(), i, h.userSvc, m.ID); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.userSvc.Update(ctx, m, i); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// UpdateMyPassword
// @Summary UpdateMyPassword
// @Security AccessTokenHeaderName
// @Tags profile
// @Description Update my password
// @Accept json
// @Produce json
// @Param   inputBody body   MyPasswordInput true "body params"
// @Success 200     {object} domains.User
// @Failure 401,403 {object} render.ErrorResponse
// @Failure 500     {object} render.ErrorResponse
// @Router /profile/update-password [put]
func (h *ProfileHttpHandler) UpdateMyPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		m := ctx.Value(auth.UserCtx).(*domains.User)

		i := new(MyPasswordInput)
		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := i.Validate(r.Context(), h.profileSvc, m.ID); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		d := new(user.UserPasswordInput)
		d.Password = i.NewPassword
		if err := h.userSvc.UpdatePassword(ctx, m, d); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}
