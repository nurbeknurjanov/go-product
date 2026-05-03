package category

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type Params struct {
	Db *mongo.Client
}

type CategoryRepo struct {
	conn *mongo.Client
	db   *mongo.Database
	col  *mongo.Collection
}

func NewCategoryRepo(params Params) *CategoryRepo {
	db := params.Db.Database("cms")
	return &CategoryRepo{
		conn: params.Db,
		db:   db,
		col:  db.Collection("categories"),
	}
}
