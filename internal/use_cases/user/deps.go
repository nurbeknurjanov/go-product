package user

import (
	"context"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
)

type Params struct {
	UserRepo IUserRepository
}

type IUserRepository interface {
	Create(ctx context.Context, i *user.UserInput) (*domains.User, error)
	Get(ctx context.Context, ID int) (*domains.User, error)
	Update(ctx context.Context, m *domains.User, i *user.UserInputOptional) error
	Delete(ctx context.Context, m *domains.User) error
	List(ctx context.Context, f *user.UserFilter, sort *db.Sort, pagination *db.PaginationRequest) ([]*domains.User, error)
	Count(ctx context.Context, f *user.UserFilter) (int, error)

	FindOne(ctx context.Context, f *user.UserFilter) (*domains.User, error)
	UpdatePassword(ctx context.Context, m *domains.User, i *user.UserPasswordInput) error
}
