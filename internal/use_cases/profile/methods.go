package profile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"golang.org/x/crypto/bcrypt"
)

func (s *ProfileService) CheckMyCurrentPassword(ctx context.Context, myID int, password string) (*domains.User, error) {
	m, err := s.userRepo.FindOne(ctx, &user.UserFilter{ID: &myID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, validation.Errors{"currentPassword": helpers.ErrValidationLogin}
		}
		return nil, fmt.Errorf("find by ID profile service: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(m.Password), []byte(password)); err != nil {
		return nil, validation.Errors{"currentPassword": helpers.ErrValidationLogin}
	}

	return m, nil
}
