package category

import (
	"context"
	"fmt"
	"github.com/nurbeknurjanov/go-product/internal/adapters/category"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"math"
)

func (s *CategoryService) Create(ctx context.Context, m *domains.Category) error {
	if err := s.categoryRepo.Create(ctx, m); err != nil {
		return fmt.Errorf("create category service: %w", err)
	}

	return nil
}

func (s *CategoryService) Get(ctx context.Context, ID string) (*domains.Category, error) {
	m, err := s.categoryRepo.Get(ctx, ID)
	if err != nil {
		return nil, fmt.Errorf("get category service: %w", err)
	}

	return m, nil
}

func (s *CategoryService) Update(ctx context.Context, m *domains.Category, i *category.CategoryInputOptional) error {
	if err := s.categoryRepo.Update(ctx, m, i); err != nil {
		return fmt.Errorf("get category service: %w", err)
	}
	return nil
}

func (s *CategoryService) Delete(ctx context.Context, m *domains.Category) error {
	if err := s.categoryRepo.Delete(ctx, m); err != nil {
		return fmt.Errorf("delete category service: %w", err)
	}
	return nil
}

func (s *CategoryService) List(ctx context.Context, f *category.CategoryFilter, sort *db.Sort, p *db.PaginationRequest) (*db.List[*domains.Category], error) {
	list := &db.List[*domains.Category]{}

	models, err := s.categoryRepo.List(ctx, f, sort, p)
	if err != nil {
		return nil, fmt.Errorf("list category service: %w", err)
	}

	count, err := s.categoryRepo.Count(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("count category service: %w", err)
	}

	list.List = models
	list.Pagination = db.PaginationResponse{
		PaginationRequest: *p,
		Total:             count,
		PageCount:         int(math.Ceil(float64(count) / float64(p.PageSize))),
	}
	return list, nil
}
