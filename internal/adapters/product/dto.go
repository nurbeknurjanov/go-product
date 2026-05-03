package product

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"os"
)

type ProductInputOptional struct {
	Name        *string         `json:"name" extensions:"x-order=0"`
	Description json.RawMessage `json:"description" extensions:"x-order=1"` //[]byte{34, 65, 34}
}

type ProductFilter struct {
	ID          *int    `json:"id"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type ProductFileDbOutput struct {
	ID       sql.NullInt64
	FileName sql.NullString
	Url      string
}

func (fo *ProductFileDbOutput) SetUrl() {
	if fo.FileName.Valid {
		fo.Url = fmt.Sprintf("%s/%s/%s", os.Getenv("BACKEND_URL"), "public/product", fo.FileName.String)
	}
}

func (fo *ProductFileDbOutput) ToRelFileEntity() *domains.RelFile {
	return &domains.RelFile{
		ID:       int(fo.ID.Int64),
		FileName: fo.FileName.String,
		Url:      fo.Url,
	}
}
