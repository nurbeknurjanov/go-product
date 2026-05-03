package user

import "github.com/nurbeknurjanov/go-product/internal/domains"

type UserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Age      int    `json:"age"`
	// ENUM 1=Male, 2=Female
	Sex domains.SexType `json:"sex"`
	// ENUM "1"=Enabled, "0"=Disabled
	Status domains.StatusType `json:"status"`
}

type UserInputOptional struct {
	Email *string `json:"email"`
	Name  *string `json:"name"`
	Age   *int    `json:"age"`
	// ENUM 1=Male, 2=Female
	Sex *domains.SexType `json:"sex"`
	// ENUM "1"=Enabled, "0"=Disabled
	Status *domains.StatusType `json:"status"`
}

type UserPasswordInput struct {
	Password string `json:"password"`
}

type UserFilter struct {
	ID    *int    `json:"id"`
	Email *string `json:"email"`
	Name  *string `json:"name"`
	Age   *int    `json:"age"`

	Sex           *[]domains.SexType    `json:"sex,omitempty"`
	Status        *[]domains.StatusType `json:"status,omitempty"`
	CreatedAtFrom *string               `json:"createdAtFrom,omitempty"`
	CreatedAtTo   *string               `json:"createdAtTo,omitempty"`
	UpdatedAtFrom *string               `json:"updatedAtFrom,omitempty"`
	UpdatedAtTo   *string               `json:"updatedAtTo,omitempty"`

	NotID *int `json:"id"`
}
