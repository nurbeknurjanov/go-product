package profile

import (
	"context"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
)

type Params struct {
	UserRepo IUserRepository
}

type IUserRepository interface {
	FindOne(ctx context.Context, f *user.UserFilter) (*domains.User, error)
}
