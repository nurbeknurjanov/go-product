package user

import (
	"context"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/ulule/deepcopier"
	"strings"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

var columns = []string{"email", "name", "age", "sex", "status"}

func (r *UserRepo) Create(ctx context.Context, i *UserInput) (*domains.User, error) {
	insertColumns := append(
		columns[:1],
		append([]string{"encrypted_password"}, columns[1:]...)...,
	)
	sql, args, err := psql.Insert("users").Columns(insertColumns...).
		Values(i.Email, i.Password, i.Name, i.Age, i.Sex, i.Status).
		Suffix("RETURNING " + strings.Join([]string{"id", "created_at", "updated_at"}, ",")).ToSql()
	if err != nil {
		return nil, fmt.Errorf("create user sql: %w", err)
	}

	m := &domains.User{}
	if err := deepcopier.Copy(i).To(m); err != nil {
		return nil, fmt.Errorf("copy dto to user model: %w", err)
	}

	row := r.db.QueryRowContext(ctx, sql, args...)
	if err := row.Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, fmt.Errorf("create user scan: %w %s", err, sql)
	}
	return m, nil
}

func (r *UserRepo) Update(ctx context.Context, m *domains.User, i *UserInputOptional) error {
	q := psql.Update("users m")
	updateColumns := []string{}

	if i.Email != nil {
		q = q.Set("email", *i.Email)
		updateColumns = append(updateColumns, "m.email")
	}
	if i.Name != nil {
		q = q.Set("name", *i.Name)
		updateColumns = append(updateColumns, "m.name")
	}
	if i.Age != nil {
		q = q.Set("age", *i.Age)
		updateColumns = append(updateColumns, "m.age")
	}
	if i.Sex != nil {
		q = q.Set("sex", *i.Sex)
		updateColumns = append(updateColumns, "m.sex")
	}
	if i.Status != nil {
		q = q.Set("status", *i.Status)
		updateColumns = append(updateColumns, "m.status")
	}

	if len(updateColumns) == 0 {
		return nil
	}

	conditions := r.where(&UserFilter{ID: &m.ID})
	q = q.Where(conditions)

	q = q.Suffix("RETURNING " + strings.Join(updateColumns, ", "))
	sql, args, err := q.ToSql()
	if err != nil {
		return fmt.Errorf("update user sql: %w", err)
	}

	row := r.db.QueryRowxContext(ctx, sql, args...)
	if err := row.StructScan(m); err != nil {
		return fmt.Errorf("update user scan: %w", err)
	}
	return nil
}

func (r *UserRepo) Get(ctx context.Context, ID int) (*domains.User, error) {
	f := &UserFilter{
		ID: &ID,
	}
	return r.FindOne(ctx, f)
}

func (r *UserRepo) FindOne(ctx context.Context, f *UserFilter) (*domains.User, error) {
	m := &domains.User{}

	selectColumns := append(columns, "id", "created_at", "updated_at", "encrypted_password")

	conditions := r.where(f)
	sql, args, err := psql.Select(selectColumns...).From("users m").Where(conditions).ToSql()
	if err != nil {
		return nil, fmt.Errorf("get user sql: %w", err)
	}

	row := r.db.QueryRowxContext(ctx, sql, args...)
	if err := row.StructScan(m); err != nil {
		return nil, fmt.Errorf("get user scan: %w", err)
	}

	return m, nil
}

func (r *UserRepo) Delete(ctx context.Context, m *domains.User) error {
	query := fmt.Sprintf("DELETE FROM users WHERE id = $1")
	if _, err := r.db.ExecContext(ctx, query, m.ID); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}

func (r *UserRepo) List(ctx context.Context, f *UserFilter, s *db.Sort, p *db.PaginationRequest) ([]*domains.User, error) {
	list := []*domains.User{}

	selectColumns := append(columns, "id", "created_at", "updated_at")

	q := psql.Select(selectColumns...).From("users m")
	conditions := r.where(f)
	q = q.Where(conditions)

	q = q.Limit(p.PageSize).Offset(p.PageSize * p.PageNumber)

	if s.SortField == "" {
		q = q.OrderBy("m.id ASC")
	} else {
		q = q.OrderBy(fmt.Sprintf("m.%s %s", s.SortField, s.SortDirection))
	}

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, fmt.Errorf("list user sql: %w", err)
	}

	//rows, err := r.db.QueryContext(ctx, sql, args...)
	rows, err := r.db.QueryxContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list user query: %w", err)
	}

	for rows.Next() {
		m := new(domains.User)
		if err := rows.StructScan(m); err != nil {
			return nil, fmt.Errorf("list user scan: %w", err)
			//continue
		}

		list = append(list, m)
	}

	return list, nil
}

func (r *UserRepo) Count(ctx context.Context, f *UserFilter) (int, error) {
	q := psql.Select("COUNT(*)").From("users m").Where(r.where(f))
	sql, args, err := q.ToSql()
	if err != nil {
		return 0, fmt.Errorf("count users sql: %w", err)
	}

	row := r.db.QueryRowContext(ctx, sql, args...)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("count users scan: %w", err)
	}

	return count, nil
}

func (r *UserRepo) where(f *UserFilter) (AndConditions sq.And) {
	if f.ID != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.id": *f.ID})
	}
	if f.NotID != nil {
		AndConditions = append(AndConditions, sq.NotEq{"m.id": *f.NotID})
	}
	if f.Name != nil {
		AndConditions = append(AndConditions, sq.ILike{"m.name": "%" + *f.Name + "%"})
	}
	if f.Email != nil {
		AndConditions = append(AndConditions, sq.ILike{"m.email": "%" + *f.Email + "%"})
	}
	if f.Age != nil {
		AndConditions = append(AndConditions, sq.Eq{"m.age": *f.Age})
	}

	if f.Sex != nil {
		var sexConditions sq.Or
		for _, val := range *f.Sex {
			sexConditions = append(sexConditions, sq.Eq{"m.sex": val})
		}
		AndConditions = append(AndConditions, sexConditions)
	}

	if f.Status != nil {
		var statusConditions sq.Or
		for _, val := range *f.Status {
			statusConditions = append(statusConditions, sq.Eq{"m.status": val})
		}
		AndConditions = append(AndConditions, statusConditions)
	}

	if f.CreatedAtFrom != nil {
		AndConditions = append(AndConditions, sq.LtOrEq{"m.created_at": *f.CreatedAtFrom})
	}
	if f.CreatedAtTo != nil {
		AndConditions = append(AndConditions, sq.GtOrEq{"m.created_at": *f.CreatedAtTo})
	}

	if f.UpdatedAtFrom != nil {
		AndConditions = append(AndConditions, sq.LtOrEq{"m.updated_at": *f.UpdatedAtFrom})
	}
	if f.UpdatedAtTo != nil {
		AndConditions = append(AndConditions, sq.GtOrEq{"m.updated_at": *f.UpdatedAtTo})
	}

	return
}

func (r *UserRepo) UpdatePassword(ctx context.Context, m *domains.User, i *UserPasswordInput) error {
	q := psql.Update("users m")
	updateColumns := []string{}

	if i.Password != "" {
		q = q.Set("encrypted_password", i.Password)
		updateColumns = append(updateColumns, "m.encrypted_password")
	}

	if len(updateColumns) == 0 {
		return nil
	}

	conditions := r.where(&UserFilter{ID: &m.ID})
	q = q.Where(conditions)

	sql, args, err := q.ToSql()
	if err != nil {
		return fmt.Errorf("update password sql: %w", err)
	}

	if _, err := r.db.ExecContext(ctx, sql, args...); err != nil {
		return fmt.Errorf("update password exec: %w", err)
	}

	return nil
}
