package helpers

import (
	"errors"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var (
	ErrValidationExistUserEmail       = errors.New("User with this email already exists")
	ErrValidationPasswordAreNotEqual  = errors.New("Passwords are not equal")
	ErrValidationCurrentPasswordWrong = errors.New("Current password is wrong")
	ErrValidationNumber               = errors.New("Must be a number")
	ErrValidationBoolean              = errors.New("Must be boolean")
	ErrValidationLogin                = errors.New("Login not found")
)

func RequiredIfRule(condition bool) validation.RuleFunc {
	return func(value any) error {
		if condition {
			return validation.Validate(value, validation.Required)
		}

		return nil
	}
}

func NumberRule() validation.RuleFunc {
	return func(value any) error {
		switch value.(type) {
		case int:
			return nil
		case *int:
			return nil
		case float64:
			return nil
		case *float64:
			return nil
		default:
			return ErrValidationNumber
		}
	}
}

func BooleanRule() validation.RuleFunc {
	return func(value any) error {
		switch value.(type) {
		case bool:
			return nil
		default:
			return ErrValidationBoolean
		}
	}
}
