package product

import (
	"context"
	"encoding/json"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"go.opentelemetry.io/otel"
	"strings"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

var columns = []string{"name", "description"}

func (r *ProductRepo) Create(ctx context.Context, m *domains.Product) error {
	//если m.Description будет нил, тогда сохранится нул, а если имеет значение, тогда драйвер сумеет понять
	//и положить значение вместо адреса
	sql, args, err := psql.Insert("products").Columns(columns...).
		Values(m.Name, m.Description).
		Suffix("RETURNING " + strings.Join([]string{"id", "created_at", "updated_at"}, ",")).ToSql()
	if err != nil {
		return fmt.Errorf("create product sql: %w", err)
	}

	row := r.db.QueryRowContext(ctx, sql, args...)
	if err := row.Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return fmt.Errorf("create product scan: %w", err)
	}
	return nil
}

func (r *ProductRepo) Update(ctx context.Context, m *domains.Product, i *ProductInputOptional) error {
	q := psql.Update("products m")
	updateColumns := []string{}

	if i.Name != nil {
		q = q.Set("name", *i.Name)
		updateColumns = append(updateColumns, "m.name")
	}

	if i.Description != nil {
		if string(i.Description) == "null" {
			q = q.Set("description", nil)
		} else {
			q = q.Set("description", string(i.Description[1:len(i.Description)-1])) //remove 34 "
		}
		updateColumns = append(updateColumns, "m.description")
	}

	if len(updateColumns) == 0 {
		return nil
	}

	conditions := r.where(&ProductFilter{ID: &m.ID})
	q = q.Where(conditions)

	q = q.Suffix("RETURNING " + strings.Join(updateColumns, ", "))
	sql, args, err := q.ToSql()
	if err != nil {
		return fmt.Errorf("update product sql: %w", err)
	}

	row := r.db.QueryRowxContext(ctx, sql, args...)
	if err := row.StructScan(m); err != nil {
		return fmt.Errorf("update product scan: %w", err)
	}
	return nil
}

func (r *ProductRepo) Get(ctx context.Context, ID int) (*domains.Product, error) {
	tracer := otel.Tracer(domains.TracerName)
	ctx, span := tracer.Start(ctx, "ProductRepo.Get") //span всегда привязывается к контексту
	defer span.End()

	f := &ProductFilter{
		ID: &ID,
	}
	return r.FindOne(ctx, f)
}

func (r *ProductRepo) FindOne(ctx context.Context, f *ProductFilter) (*domains.Product, error) {
	m := &domains.Product{}

	selectColumns := append(columns, "id", "created_at", "updated_at")

	conditions := r.where(f)
	sql, args, err := psql.Select(selectColumns...).From("products m").Where(conditions).ToSql()
	if err != nil {
		return nil, fmt.Errorf("get product sql: %w", err)
	}

	row := r.db.QueryRowxContext(ctx, sql, args...)
	if err := row.StructScan(m); err != nil {
		return nil, fmt.Errorf("get product scan: %w", err)
	}

	return m, nil
}

func (r *ProductRepo) Delete(ctx context.Context, m *domains.Product) error {
	query := fmt.Sprintf("DELETE FROM products WHERE id = $1")
	if _, err := r.db.ExecContext(ctx, query, m.ID); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

func (r *ProductRepo) List(ctx context.Context, f *ProductFilter, s *db.Sort, p *db.PaginationRequest) ([]*domains.Product, error) {
	list := []*domains.Product{}

	selectColumns := append(columns, "m.id", "m.created_at", "m.updated_at",
		"json_agg(json_build_object('id', f.id, 'fileName', f.file_name)) FILTER (WHERE f.id IS NOT NULL) AS images")

	q := psql.Select(selectColumns...).From("products m").
		LeftJoin("files f ON (f.model_id = m.id AND f.model_name='Product' AND f.data ->>'type'=?)", domains.FILE_TYPE_IMAGES)
	conditions := r.where(f)
	//conditions = append(conditions, sq.Expr("f.id IS NOT NULL"))
	q = q.Where(conditions)

	q = q.GroupBy("m.id")

	q = q.Limit(p.PageSize).Offset(p.PageSize * p.PageNumber)

	if s.SortField == "" {
		q = q.OrderBy("m.id ASC")
	} else {
		q = q.OrderBy(fmt.Sprintf("m.%s %s", s.SortField, s.SortDirection))
	}

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, fmt.Errorf("list product sql: %w", err)
	}

	//rows, err := r.db.QueryContext(ctx, sql, args...)
	rows, err := r.db.QueryxContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list product query: %w", err)
	}

	for rows.Next() {
		m := new(domains.Product)
		var imagesJson []byte
		//fo := new(ProductFileDbOutput)

		if err := rows.Scan(&m.Name, &m.Description, &m.ID, &m.CreatedAt, &m.UpdatedAt, &imagesJson); //&fo.ID, &fo.FileName,
		err != nil {
			return nil, fmt.Errorf("list product scan: %w", err)
		}

		if imagesJson != nil {
			if err := json.Unmarshal(imagesJson, &m.Images); err != nil {
				return nil, fmt.Errorf("list product images scan: %w", err)
			}
		}

		/*if fo.ID.Valid {
			fo.SetUrl()
			m.Images = append(m.Images, fo.ToRelFileEntity())
		}*/

		list = append(list, m)
	}

	return list, nil
}

func (r *ProductRepo) Count(ctx context.Context, f *ProductFilter) (int, error) {
	q := psql.Select("COUNT(*)").From("products m").Where(r.where(f))
	sql, args, err := q.ToSql()
	if err != nil {
		return 0, fmt.Errorf("count products sql: %w", err)
	}

	row := r.db.QueryRowContext(ctx, sql, args...)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("count products scan: %w", err)
	}

	return count, nil
}

func (r *ProductRepo) where(f *ProductFilter) (AndConditions sq.And) {
	if f.ID != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.id": *f.ID})
	}
	if f.Name != nil {
		AndConditions = append(AndConditions, sq.ILike{"m.name": "%" + *f.Name + "%"})
	}
	if f.Description != nil {
		AndConditions = append(AndConditions, sq.ILike{"m.description": "%" + *f.Description + "%"})
	}
	return
}
