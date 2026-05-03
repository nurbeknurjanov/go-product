package category

import (
	"context"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	categoryRepo "github.com/nurbeknurjanov/go-product/internal/adapters/category"
	"github.com/nurbeknurjanov/go-product/internal/domains"
)

func ValidateEntity(ctx context.Context, m *domains.Category) error {
	return validation.ValidateStructWithContext(ctx, m, validation.Field(&m.Name, validation.Required))
}

func ValidateInputOptional(ctx context.Context, m *categoryRepo.CategoryInputOptional) error {
	return validation.ValidateStructWithContext(ctx, m, validation.Field(&m.Name, validation.Required))
}
