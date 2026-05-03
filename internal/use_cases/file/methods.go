package file

import (
	"context"
	"fmt"
	"github.com/nurbeknurjanov/go-product/internal/adapters/file"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/fs"
	"math"
	"mime/multipart"
)

func (s *FileService) Create(ctx context.Context, m *domains.File, f multipart.File) error {
	return s.tx.Wrap(ctx, func(ctx context.Context) error {
		if err := fs.SaveFile(f, m.FileName); err != nil {
			return fmt.Errorf("create file on fs: %w", err)
		}
		if err := s.fileRepo.Create(ctx, m); err != nil {
			return fmt.Errorf("create file service: %w", err)
		}
		if m.ModelName == "Product" {
			if err := s.deleteCache(ctx, m.ModelId); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *FileService) Get(ctx context.Context, ID int) (*domains.File, error) {
	m, err := s.fileRepo.Get(ctx, ID)
	if err != nil {
		return nil, fmt.Errorf("get file service: %w", err)
	}
	return m, nil
}

func (s *FileService) Delete(ctx context.Context, m *domains.File) error {
	return s.tx.Wrap(ctx, func(ctx context.Context) error {
		if err := s.fileRepo.Delete(ctx, m); err != nil {
			return fmt.Errorf("delete file service: %w", err)
		}

		if err := fs.DeleteFile(m.FileName); err != nil {
			return fmt.Errorf("delete file in file service: %w", err)
		}

		if m.ModelName == "Product" {
			if err := s.deleteCache(ctx, m.ModelId); err != nil {
				return err
			}
		}
		/*if m.ID%2 != 0 {
			return errors.New("I dont want to delete")
		}*/
		return nil
	})
}

func (s *FileService) List(ctx context.Context, f *file.FileFilter, sort *db.Sort, p *db.PaginationRequest) (*db.List[*domains.File], error) {
	list := &db.List[*domains.File]{}

	models, err := s.fileRepo.List(ctx, f, sort, p)
	if err != nil {
		return nil, fmt.Errorf("list file service: %w", err)
	}

	count, err := s.fileRepo.Count(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("count file service: %w", err)
	}

	list.List = models
	list.Pagination = db.PaginationResponse{
		PaginationRequest: *p,
		Total:             count,
		PageCount:         int(math.Ceil(float64(count) / float64(p.PageSize))),
	}
	return list, nil
}

func (s *FileService) FindOne(ctx context.Context, f *file.FileFilter) (*domains.File, error) {
	u, err := s.fileRepo.FindOne(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("find file service: %w", err)
	}
	return u, nil
}

func (s *FileService) deleteCache(ctx context.Context, productID int) error {
	key := "product:" + fmt.Sprint(productID)
	if err := s.rdb.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("delete cache product in file service %w", err)
	}
	return nil
}
