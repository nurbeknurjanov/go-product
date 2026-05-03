package guest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/auth"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"golang.org/x/crypto/bcrypt"
)

func (s *GuestService) Signup(ctx context.Context, i *user.UserInput) (*auth.Tokens, error) {
	password, err := helpers.EncryptString(i.Password)
	if err != nil {
		return nil, fmt.Errorf("encrypt password guest service: %w", err)
	}
	i.Password = password

	m, err := s.userRepo.Create(ctx, i)
	if err != nil {
		return nil, fmt.Errorf("signup guest service: %w", err)
	}

	go func() {
		if err := s.mailer.SendMessage(m.Name, m.Email,
			"Вы успешно зарегистрировались",
			"Добро пожаловать\r\nРады вас видеть"); err != nil {
			s.logger.Error(fmt.Errorf("send email service: %w", err))
			return
		}
		s.logger.Info("Successfully email has sent in sign up")
	}()

	tokens := auth.GenerateTokens(m)
	return tokens, nil
}

func (s *GuestService) Login(ctx context.Context, i *auth.LoginInput) (*auth.Tokens, error) {
	m, err := s.findByEmailAndCheckPassword(ctx, i.Email, i.Password)
	if err != nil {
		return nil, err
	} //dont wrap error

	tokens := auth.GenerateTokens(m)
	return tokens, nil
}

func (s *GuestService) findByEmailAndCheckPassword(ctx context.Context, email, password string) (*domains.User, error) {
	m, err := s.userRepo.FindOne(ctx, &user.UserFilter{Email: &email})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, validation.Errors{"email": helpers.ErrValidationLogin}
		}
		return nil, fmt.Errorf("login guest service: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(m.Password), []byte(password)); err != nil {
		return nil, validation.Errors{"password": helpers.ErrValidationLogin}
	}

	return m, nil
}

func (s *GuestService) GetAccessToken(ctx context.Context) string {
	u := ctx.Value(auth.UserCtx)
	token := auth.GenerateAccessToken(u)

	return token
}
