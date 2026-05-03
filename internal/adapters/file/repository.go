package file

import (
	"github.com/jmoiron/sqlx"
)

type Params struct {
	Db *sqlx.DB
}

type FileRepo struct {
	db *sqlx.DB
}

func NewFileRepo(params Params) *FileRepo {
	return &FileRepo{
		db: params.Db,
	}
}
