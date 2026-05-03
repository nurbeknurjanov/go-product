package profile

import (
	"context"
	"errors"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/profile"
	userService "github.com/nurbeknurjanov/go-product/internal/use_cases/user"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
)

func ValidateMyProfileInputOptional(ctx context.Context, i *user.UserInputOptional, userSvc *userService.UserService, userID int) error {
	fmt.Println("i.Sex", i.Sex)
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

type MyPasswordInput struct {
	CurrentPassword   string `json:"currentPassword"`
	NewPassword       string `json:"newPassword"`
	RepeatNewPassword string `json:"repeatNewPassword"`
}

func (i *MyPasswordInput) Validate(ctx context.Context, profileSvc *profile.ProfileService, myID int) error {
	return validation.ValidateStructWithContext(ctx, i,
		validation.Field(&i.CurrentPassword, append(domains.UserRules["Password"], validation.By(func(value interface{}) error {
			if value != "" {
				_, err := profileSvc.CheckMyCurrentPassword(ctx, myID, value.(string))
				if err != nil {
					return helpers.ErrValidationCurrentPasswordWrong
				}
			}
			return nil
		}))...),
		validation.Field(&i.NewPassword, domains.UserRules["Password"]...),
		validation.Field(&i.RepeatNewPassword,
			append(domains.UserRules["Password"], validation.By(func(value interface{}) error {
				if value.(string) != i.NewPassword {
					return helpers.ErrValidationPasswordAreNotEqual
				}
				return nil
			}))...,
		),
	)
}
