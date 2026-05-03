package adapters

import (
	"github.com/jmoiron/sqlx"
	"github.com/nurbeknurjanov/go-product/internal/adapters/category"
	"github.com/nurbeknurjanov/go-product/internal/adapters/file"
	"github.com/nurbeknurjanov/go-product/internal/adapters/product"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"go.mongodb.org/mongo-driver/mongo"
)

type Params struct {
	Db      *sqlx.DB
	MongoDb *mongo.Client
}

type Repositories struct {
	Transaction  *db_postgres.Transaction
	ProductRepo  *product.ProductRepo
	CategoryRepo *category.CategoryRepo
	UserRepo     *user.UserRepo
	FileRepo     *file.FileRepo
}

func NewRepositories(params Params) *Repositories {
	return &Repositories{
		Transaction: db_postgres.NewTransaction(db_postgres.TransactionParams{
			Db: params.Db,
		}),
		ProductRepo: product.NewProductRepo(product.Params{
			Db: params.Db,
		}),
		UserRepo: user.NewUserRepo(user.Params{
			Db: params.Db,
		}),
		FileRepo: file.NewFileRepo(file.Params{
			Db: params.Db,
		}),

		CategoryRepo: category.NewCategoryRepo(category.Params{
			Db: params.MongoDb,
		}),
	}
}
