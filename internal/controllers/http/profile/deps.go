package profile

import (
	"github.com/nurbeknurjanov/go-product/internal/use_cases/profile"
	userService "github.com/nurbeknurjanov/go-product/internal/use_cases/user"
)

type Params struct {
	ProfileService *profile.ProfileService
	UserService    *userService.UserService
}
