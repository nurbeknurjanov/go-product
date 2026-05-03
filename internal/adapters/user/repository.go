package user

import (
	"github.com/jmoiron/sqlx"
)

type Params struct {
	Db *sqlx.DB
}

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(params Params) *UserRepo {
	return &UserRepo{
		db: params.Db,
	}
}
