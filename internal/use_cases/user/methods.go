package user

import (
	"context"
	"fmt"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"math"
)

func (s *UserService) Create(ctx context.Context, i *user.UserInput) (*domains.User, error) {
	password, err := helpers.EncryptString(i.Password)
	if err != nil {
		return nil, fmt.Errorf("encrypt password user service: %w", err)
	}
	i.Password = password

	m, err := s.userRepo.Create(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("create user service: %w", err)
	}
	return m, nil
}

func (s *UserService) Get(ctx context.Context, ID int) (*domains.User, error) {
	m, err := s.userRepo.Get(ctx, ID)
	if err != nil {
		return nil, fmt.Errorf("get user service: %w", err)
	}
	return m, nil
}

func (s *UserService) Update(ctx context.Context, m *domains.User, i *user.UserInputOptional) error {
	if err := s.userRepo.Update(ctx, m, i); err != nil {
		return fmt.Errorf("get user service: %w", err)
	}
	return nil
}

func (s *UserService) Delete(ctx context.Context, m *domains.User) error {
	if err := s.userRepo.Delete(ctx, m); err != nil {
		return fmt.Errorf("delete user service: %w", err)
	}
	return nil
}

func (s *UserService) List(ctx context.Context, f *user.UserFilter, sort *db.Sort, p *db.PaginationRequest) (*db.List[*domains.User], error) {
	list := &db.List[*domains.User]{}

	models, err := s.userRepo.List(ctx, f, sort, p)
	if err != nil {
		return nil, fmt.Errorf("list user service: %w", err)
	}

	count, err := s.userRepo.Count(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("count user service: %w", err)
	}

	list.List = models
	list.Pagination = db.PaginationResponse{
		PaginationRequest: *p,
		Total:             count,
		PageCount:         int(math.Ceil(float64(count) / float64(p.PageSize))),
	}
	return list, nil
}

func (s *UserService) FindOne(ctx context.Context, f *user.UserFilter) (*domains.User, error) {
	u, err := s.userRepo.FindOne(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("find user service: %w", err)
	}
	return u, nil
}

func (s *UserService) UpdatePassword(ctx context.Context, m *domains.User, i *user.UserPasswordInput) error {
	password, err := helpers.EncryptString(i.Password)
	if err != nil {
		return fmt.Errorf("encrypt update password user service: %w", err)
	}
	i.Password = password

	if err := s.userRepo.UpdatePassword(ctx, m, i); err != nil {
		return fmt.Errorf("update password user service: %w", err)
	}
	return nil
}
