package domains

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
)

type SexType int8

const (
	_          SexType = iota
	SEX_MALE   SexType = iota
	SEX_FEMALE SexType = iota
)

type StatusType string

const (
	STATUS_ENABLED  StatusType = "1"
	STATUS_DISABLED StatusType = "0"
)

type User struct {
	ID       int    `json:"id" extensions:"x-order=0"`
	Email    string `json:"email" extensions:"x-order=1"`
	Password string `json:"-" db:"encrypted_password"`
	Name     string `json:"name" extensions:"x-order=2"`
	Age      int    `json:"age" extensions:"x-order=3"`
	// ENUM 1=Male, 2=Female
	Sex SexType `json:"sex" extensions:"x-order=4"`
	// ENUM "1"=Enabled, "0"=Disabled
	Status    StatusType `json:"status" extensions:"x-order=5"`
	CreatedAt string     `json:"createdAt" db:"created_at" extensions:"x-order=6"`
	UpdatedAt string     `json:"updatedAt" db:"updated_at" extensions:"x-order=7"`
}

var UserRules = map[string][]validation.Rule{
	"Name":     {validation.Required},
	"Email":    {validation.Required, is.Email},
	"Password": {validation.By(helpers.RequiredIfRule(true)), validation.Length(6, 100)},
	"Age":      {validation.Required, validation.By(helpers.NumberRule())},
	"Sex": {validation.Required,
		validation.In(SEX_MALE, SEX_FEMALE).Error("Must be a valid sex value")},
	"Status": {validation.Required,
		validation.In(STATUS_ENABLED, STATUS_DISABLED).Error("Must be a valid status value")},
}
