package user

import (
	"context"
	"errors"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	userService "github.com/nurbeknurjanov/go-product/internal/use_cases/user"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
)

func ValidateInput(ctx context.Context, i *user.UserInput, userSvc *userService.UserService) error {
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

func ValidateInputOptional(ctx context.Context, i *user.UserInputOptional, userSvc *userService.UserService, userID int) error {
	fields := []*validation.FieldRules{
		validation.Field(&i.Name, domains.UserRules["Name"][1:]...),
		validation.Field(&i.Email,
			append(domains.UserRules["Email"][1:], validation.By(func(value any) error {
				email := value.(*string)
				if email == nil {
					return nil
				}

				u, _ := userSvc.FindOne(ctx, &user.UserFilter{Email: email, NotID: &userID})
				if u != nil {
					return helpers.ErrValidationExistUserEmail
				}
				return nil
			}))...,
		),
		validation.Field(&i.Age, domains.UserRules["Age"][1:]...),
		validation.Field(&i.Sex, validation.When(
			i.Sex != nil && *i.Sex == 0,
			validation.By(func(value interface{}) error {
				return errors.New("Must be a valid sex value")
			}),
		), validation.When(
			i.Sex != nil,
			domains.UserRules["Sex"][1:]...,
		)),
		validation.Field(&i.Status, domains.UserRules["Status"][1:]...),
	}
	return validation.ValidateStructWithContext(ctx, i, fields...)
}

func ValidatePasswordInput(ctx context.Context, d *user.UserPasswordInput) error {
	return validation.ValidateStructWithContext(ctx, d, validation.Field(&d.Password, domains.UserRules["Password"]...))
}
