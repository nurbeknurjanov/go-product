package guest

import (
	"context"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	userService "github.com/nurbeknurjanov/go-product/internal/use_cases/user"
	"github.com/nurbeknurjanov/go-product/pkg/auth"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
)

func ValidateLoginInput(ctx context.Context, i *auth.LoginInput) error {
	return validation.ValidateStructWithContext(ctx, i,
		validation.Field(&i.Email, validation.Required, is.Email),
		validation.Field(&i.Password, validation.Required),
	)
}

func ValidateSignupInput(ctx context.Context, i *user.UserInput, userSvc *userService.UserService) error {
	fields := []*validation.FieldRules{
		validation.Field(&i.Name, domains.UserRules["Name"]...),
		validation.Field(&i.Email,
			append(domains.UserRules["Email"], validation.By(func(value any) error {
				email := value.(string)
				u, _ := userSvc.FindOne(ctx, &user.UserFilter{Email: &email})
				if u != nil {
					return helpers.ErrValidationExistUserEmail
				}
				return nil
			}))...,
		),
		validation.Field(&i.Password, domains.UserRules["Password"]...),
		validation.Field(&i.Age, domains.UserRules["Age"]...),
		validation.Field(&i.Sex, domains.UserRules["Sex"]...),
		validation.Field(&i.Status, domains.UserRules["Status"]...),
	}
	return validation.ValidateStructWithContext(ctx, i, fields...)
}
