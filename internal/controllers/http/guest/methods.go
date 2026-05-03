package guest

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/auth"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
	"strings"
)

// Signup
// @Summary Signup
// @Tags guest
// @Description Signup
// @Accept json
// @Produce json
// @Param   inputBody body user.UserInput true "body params"
// @Success 200     {object} auth.Tokens
// @Failure 400,422 {object} render.ErrorResponseWithFields
// @Failure 500     {object} render.ErrorResponse
// @Router /guest/signup [post]
func (h *GuestHttpHandler) Signup() http.HandlerFunc {
	_ = (*domains.User)(nil)
	return func(w http.ResponseWriter, r *http.Request) {
		i := new(user.UserInput)

		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateSignupInput(r.Context(), i, h.userSvc); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		tokens, err := h.guestSvc.Signup(r.Context(), i)
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, tokens, http.StatusOK)
	}
}

// Login
// @Summary Login
// @Tags guest
// @Description Login
// @Accept json
// @Produce json
// @Param   inputBody body auth.LoginInput true "body params"
// @Success 200     {object} auth.Tokens
// @Failure 400,422 {object} render.ErrorResponseWithFields
// @Failure 500     {object} render.ErrorResponse
// @Router /guest/login [post]
func (h *GuestHttpHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		i := new(auth.LoginInput)

		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateLoginInput(r.Context(), i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		tokens, err := h.guestSvc.Login(r.Context(), i)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest) //dont wrap error
			return
		}
		render.JSON(w, tokens, http.StatusOK)
	}
}

// GetAccessToken
// @Summary GetAccessToken
// @Security RefreshTokenHeaderName
// @Tags guest
// @Description Get access token
// @Accept json
// @Produce json
// @Success 200     {object} string
// @Failure 400,422 {object} render.ErrorResponseWithFields
// @Failure 500     {object} render.ErrorResponse
// @Router /guest/get-access-token [get]
func (h *GuestHttpHandler) GetAccessToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accessToken := h.guestSvc.GetAccessToken(r.Context())
		render.Text(w, accessToken, http.StatusOK)
	}
}

const (
	numberOfPartitions = 3
)

func generateUUIDs() [numberOfPartitions]string {
	var uuids [numberOfPartitions]string
	for i := 0; i < numberOfPartitions; i++ {
		uuids[i] = uuid.NewString()
	}
	return uuids
}

func (h *GuestHttpHandler) SendKafkaMessageEvent() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		keys := generateUUIDs() //[]string{"567a8ded-bc99-4b9c-9754-9b9cb500c8a6i", "886f8173-4e27-410e-8301-5c8b188c2008i", "7cfc079c-bc9b-4839-9bcf-42c199825addi"}

		text := &strings.Builder{}
		for i := 0; i < 10; i++ {
			msg := fmt.Sprintf("hello world %d", i)
			text.WriteString(msg)
			text.WriteString("\n")

			remainder := i % numberOfPartitions //0, 1, 2, 0, 1, 2, 0, 1, 2, 0
			key := keys[remainder]              //567a8ded, 886f8173, 7cfc079c, 567a8ded, 886f8173......

			if err := h.guestSvc.Producer.Produce(msg, "my-topic", key); err != nil {
				render.Error(w, r, err, http.StatusInternalServerError)
				return
			}
		}

		render.Text(w, "Successfully sent messages:\n"+text.String(), http.StatusOK)
	}
}
