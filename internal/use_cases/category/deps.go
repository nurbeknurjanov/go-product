package category

import (
	"context"
	"github.com/nurbeknurjanov/go-product/internal/adapters/category"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
)

type Params struct {
	CategoryRepo ICategoryRepository
}

type ICategoryRepository interface {
	Create(ctx context.Context, m *domains.Category) error
	Get(ctx context.Context, ID string) (*domains.Category, error)
	Update(ctx context.Context, m *domains.Category, i *category.CategoryInputOptional) error
	Delete(ctx context.Context, m *domains.Category) error
	List(ctx context.Context, f *category.CategoryFilter, sort *db.Sort, pagination *db.PaginationRequest) ([]*domains.Category, error)
	Count(ctx context.Context, f *category.CategoryFilter) (int, error)
}
