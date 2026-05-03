package guest

import (
	"github.com/nurbeknurjanov/go-product/internal/use_cases/guest"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/user"
)

type Params struct {
	GuestService *guest.GuestService
	UserService  *user.UserService
}
