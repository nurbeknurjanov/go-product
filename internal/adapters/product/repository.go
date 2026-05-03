package product

import (
	"github.com/jmoiron/sqlx"
)

type Params struct {
	Db *sqlx.DB
}

type ProductRepo struct {
	db *sqlx.DB
}

func NewProductRepo(params Params) *ProductRepo {
	return &ProductRepo{
		db: params.Db,
	}
}
