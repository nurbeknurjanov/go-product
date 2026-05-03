package file

import (
	"context"
	dsql "database/sql"
	"encoding/json"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"strings"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

var columns = []string{"model_name", "model_id", "file_name", "original_file_name", "data"}

func (r *FileRepo) Create(ctx context.Context, m *domains.File) error {
	var DataString *string
	if m.Data != nil && len(m.Data) > 0 {
		j, err := json.Marshal(m.Data)
		if err != nil {
			return fmt.Errorf("prepare data create file sql: %w", err)
		}
		DataString = new(string)
		*DataString = string(j)
	}

	insertColumns := columns
	sql, args, err := psql.Insert("files").Columns(insertColumns...).
		Values(m.ModelName, m.ModelId, m.FileName, m.OriginalFileName, DataString).
		Suffix("RETURNING " + strings.Join([]string{"id", "created_at", "updated_at"}, ",")).ToSql()
	if err != nil {
		return fmt.Errorf("create file sql: %w", err)
	}

	row := r.db.QueryRowContext(ctx, sql, args...)
	if err := row.Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return fmt.Errorf("create file scan: %w %s", err, sql)
	}

	m.SetUrl()
	return nil
}

func (r *FileRepo) Get(ctx context.Context, ID int) (*domains.File, error) {
	f := &FileFilter{
		ID: &ID,
	}
	return r.FindOne(ctx, f)
}

func (r *FileRepo) FindOne(ctx context.Context, f *FileFilter) (*domains.File, error) {
	m := &domains.File{}

	selectColumns := append(columns, "id", "created_at", "updated_at")

	conditions := r.where(f)
	sql, args, err := psql.Select(selectColumns...).From("files m").Where(conditions).ToSql()
	if err != nil {
		return nil, fmt.Errorf("get file sql: %w", err)
	}

	row := r.db.QueryRowxContext(ctx, sql, args...)

	var DataString *string
	if err := row.Scan(&m.ModelName, &m.ModelId, &m.FileName, &m.OriginalFileName, &DataString,
		&m.ID, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, fmt.Errorf("get file scan: %w", err)
	}
	if DataString != nil {
		if err := json.Unmarshal([]byte(*DataString), &m.Data); err != nil {
			return nil, fmt.Errorf("prepare data scan file sql: %w", err)
		}
	}

	m.SetUrl()

	return m, nil
}

func (r *FileRepo) Delete(ctx context.Context, m *domains.File) error {
	tx, hasTx := ctx.Value("tx").(*dsql.Tx)

	sql := fmt.Sprintf("DELETE FROM files WHERE id = $1")

	if hasTx {
		if _, err := tx.ExecContext(ctx, sql, m.ID); err != nil {
			return fmt.Errorf("delete file: %w", err)
		}
		return nil
	}

	if _, err := r.db.ExecContext(ctx, sql, m.ID); err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

/*func (r *FileRepo) DeleteStandardTx(ctx context.Context, m *domains.File) error {
	tx, _ := r.db.Begin()
	sql := fmt.Sprintf("DELETE FROM files WHERE id = $1")
	if _, err := tx.ExecContext(ctx, sql, m.ID); err != nil {
		return fmt.Errorf("delete file: %w", err)
	}

	if m.ID%2 != 0 {
		return tx.Rollback()
	} else {
		return tx.Commit()
	}
}
*/

func (r *FileRepo) List(ctx context.Context, f *FileFilter, s *db.Sort, p *db.PaginationRequest) ([]*domains.File, error) {
	list := []*domains.File{}

	selectColumns := append(columns, "id", "created_at", "updated_at")

	q := psql.Select(selectColumns...).From("files m")
	conditions := r.where(f)
	q = q.Where(conditions)

	if p != nil {
		q = q.Limit(p.PageSize).Offset(p.PageSize * p.PageNumber)
	}

	if s != nil {
		if s.SortField == "" {
			q = q.OrderBy("m.id ASC")
		} else {
			q = q.OrderBy(fmt.Sprintf("m.%s %s", s.SortField, s.SortDirection))
		}
	}

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, fmt.Errorf("list file sql: %w", err)
	}

	//rows, err := r.db.QueryContext(ctx, sql, args...)
	rows, err := r.db.QueryxContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list file query: %w", err)
	}

	for rows.Next() {
		var DataString *string

		m := new(domains.File)
		if err := rows.Scan(&m.ModelName, &m.ModelId, &m.FileName, &m.OriginalFileName, &DataString,
			&m.ID, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("list file scan: %w", err)
			//continue
		}

		if DataString != nil {
			if err := json.Unmarshal([]byte(*DataString), &m.Data); err != nil {
				return nil, fmt.Errorf("prepare data scan file sql: %w", err)
			}
		}

		m.SetUrl()
		list = append(list, m)
	}

	return list, nil
}

func (r *FileRepo) Count(ctx context.Context, f *FileFilter) (int, error) {
	q := psql.Select("COUNT(*)").From("files m").Where(r.where(f))
	sql, args, err := q.ToSql()
	if err != nil {
		return 0, fmt.Errorf("count files sql: %w", err)
	}

	row := r.db.QueryRowContext(ctx, sql, args...)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("count files scan: %w", err)
	}

	return count, nil
}

func (r *FileRepo) where(f *FileFilter) (AndConditions sq.And) {
	if f.ID != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.id": *f.ID})
	}
	if f.ModelName != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.model_name": *f.ModelName})
	}
	if f.ModelId != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.model_id": *f.ModelId})
	}
	if f.FileName != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.file_name": *f.FileName})
	}
	if f.Data != nil {
		AndConditions = append(AndConditions,
			sq.Expr("m.data ->> 'type' = ?", f.Data["type"]), //тут ошибка
		)
	}
	return
}
