package product

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/nurbeknurjanov/go-product/internal/adapters/file"
	"github.com/nurbeknurjanov/go-product/internal/adapters/product"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/fs"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"math"
)

func (s *ProductService) CreateWithFiles(ctx context.Context, m *domains.Product, fileModels []*domains.File) error {
	return s.tx.Wrap(ctx, func(ctx context.Context) error {
		if err := s.productRepo.Create(ctx, m); err != nil {
			return fmt.Errorf("create product service: %w", err)
		}

		for _, fm := range fileModels {
			fm.ModelId = m.ID
			if err := s.fileRepo.Create(ctx, fm); err != nil {
				return fmt.Errorf("create file in product service: %w", err)
			}

			if err := fs.SaveFile(fm.FileReader, fm.FileName); err != nil {
				return fmt.Errorf("save file in product service: %w", err)
			}
			//fm.FileReader.Close()

			m.Images = append(m.Images, fm.ToRelFileEntity())
		}

		if err := s.saveCache(ctx, m); err != nil {
			return err
		}

		return nil
	})
}

func (s *ProductService) Create(ctx context.Context, m *domains.Product) error {
	if err := s.productRepo.Create(ctx, m); err != nil {
		return fmt.Errorf("create product service: %w", err)
	}

	if err := s.saveCache(ctx, m); err != nil {
		return err
	}
	return nil
}

func (s *ProductService) Update(ctx context.Context, m *domains.Product, i *product.ProductInputOptional) error {

	if err := s.productRepo.Update(ctx, m, i); err != nil {
		return fmt.Errorf("get product service: %w", err)
	}

	if err := s.deleteCache(ctx, m.ID); err != nil {
		return err
	}
	return nil
}

func (s *ProductService) Get(ctx context.Context, ID int) (*domains.Product, error) {
	tracer := otel.Tracer(domains.TracerName)
	ctx, span := tracer.Start(ctx, "ProductService.Get") //span всегда привязывается к контексту
	defer span.End()

	m, err := s.getCache(ctx, ID)
	if err != nil {
		return nil, err
	}
	if m != nil {
		return m, nil
	}

	m, err = s.productRepo.Get(ctx, ID)
	if err != nil {
		span.SetStatus(codes.Error, "Not found a product status")
		span.AddEvent("Cant find product event", trace.WithAttributes(
			attribute.String("payload", err.Error()),
		))
		return nil, fmt.Errorf("get product service: %w", err)
	}

	ff := &file.FileFilter{ModelName: new(string)}
	*ff.ModelName = "Product"
	ff.ModelId = &m.ID
	ff.Data = map[string]any{"type": domains.FILE_TYPE_IMAGES}
	fileModels, err := s.fileRepo.List(ctx, ff, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get product service with files: %w", err)
	}
	for _, fm := range fileModels {
		m.Images = append(m.Images, fm.ToRelFileEntity())
	}

	if err := s.saveCache(ctx, m); err != nil {
		return nil, err
	}

	return m, nil
}

func (s *ProductService) Delete(ctx context.Context, m *domains.Product) error {
	return s.tx.Wrap(ctx, func(ctx context.Context) error {
		for _, Image := range m.Images {
			if err := fs.DeleteFile(Image.FileName); err != nil {
				return fmt.Errorf("delete image in fs in product service: %w", err)
			}
			if err := s.fileRepo.Delete(ctx, Image.ToFileEntity()); err != nil {
				return fmt.Errorf("delete image in product service: %w", err)
			}
		}

		if err := s.productRepo.Delete(ctx, m); err != nil {
			return fmt.Errorf("delete product service: %w", err)
		}

		if err := s.deleteCache(ctx, m.ID); err != nil {
			return err
		}
		return nil
	})
}

func (s *ProductService) List(ctx context.Context, f *product.ProductFilter, sort *db.Sort, p *db.PaginationRequest) (*db.List[*domains.Product], error) {
	list := &db.List[*domains.Product]{}

	models, err := s.productRepo.List(ctx, f, sort, p)
	if err != nil {
		return nil, fmt.Errorf("list product service: %w", err)
	}

	count, err := s.productRepo.Count(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("count product service: %w", err)
	}

	list.List = models
	list.Pagination = db.PaginationResponse{
		PaginationRequest: *p,
		Total:             count,
		PageCount:         int(math.Ceil(float64(count) / float64(p.PageSize))),
	}
	return list, nil
}

func (s *ProductService) saveCache(ctx context.Context, m *domains.Product) error {
	key := fmt.Sprintf("product:%d", m.ID)

	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("product json marshalling failed: %w", err)
	}

	err = s.rdb.Set(ctx, key, string(data), 0).Err() // 0 = без истечения срока
	if err != nil {
		return fmt.Errorf("cant save cache product service: %w", err)
	}
	return nil
}
func (s *ProductService) getCache(ctx context.Context, ID int) (*domains.Product, error) {
	key := "product:" + fmt.Sprint(ID)

	val, err := s.rdb.Get(ctx, key).Result()
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("get cache product service: %w", err)
	}

	if val != "" {
		m := &domains.Product{}
		if err := json.Unmarshal([]byte(val), m); err != nil {
			return nil, fmt.Errorf("unmarshal cache product service: %w", err)
		}
		return m, nil
	}
	return nil, nil
}
func (s *ProductService) deleteCache(ctx context.Context, ID int) error {
	key := "product:" + fmt.Sprint(ID)
	if err := s.rdb.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("delete cache product service %w", err)
	}
	return nil
}
