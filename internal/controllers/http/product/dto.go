package product

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	productRepo "github.com/nurbeknurjanov/go-product/internal/adapters/product"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

func ValidateEntity(ctx context.Context, m *domains.Product) error {
	fields := []*validation.FieldRules{
		validation.Field(&m.Name, validation.Required),
		//validation.Field(&m.Description, validation.Required),
	}

	return validation.ValidateStructWithContext(ctx, m, fields...)
}

func ValidateInputOptional(ctx context.Context, m *productRepo.ProductInputOptional) error {
	fields := []*validation.FieldRules{
		validation.Field(&m.Name, validation.Required),
	}

	return validation.ValidateStructWithContext(ctx, m, fields...)
}

type FileHeaderOrPart interface {
	*multipart.FileHeader | *multipart.Part
}

func NewFileEntity[T FileHeaderOrPart](fileHeaderOrPart T, data string) (*domains.File, error) {
	var OriginalFileName string
	var fileReader io.Reader
	if fileHeader, ok := any(fileHeaderOrPart).(*multipart.FileHeader); ok {
		/*if fileHeader == nil {
			return nil, nil
		}*/
		fileReader, _ = fileHeader.Open()
		defer fileReader.(*multipart.Part).Close()
		OriginalFileName = fileHeader.Filename
		//fileHeader.Size
		//fileHeader.Header.
	}
	if part, ok := any(fileHeaderOrPart).(*multipart.Part); ok {
		OriginalFileName = part.FileName()
		buf := &bytes.Buffer{}
		io.Copy(buf, part)
		fileReader = buf
		defer part.Close()
	}

	parts := strings.Split(OriginalFileName, ".")
	m := &domains.File{
		OriginalFileName: OriginalFileName,
		FileReader:       fileReader,
		ModelName:        "Product",
		FileName:         uuid.New().String() + "." + parts[len(parts)-1],
		Data:             map[string]any{"type": domains.FILE_TYPE_IMAGES},
	}

	if data != "" {
		if err := json.Unmarshal([]byte(data), &m.Data); err != nil {
			return nil, fmt.Errorf("unmarshal data field: %w", err)
		}
	}

	return m, nil
}

func ValidateFileEntity(ctx context.Context, m *domains.File) error {
	if m == nil {
		return nil
	}
	return validation.ValidateStructWithContext(ctx, m,
		validation.Field(&m.OriginalFileName, validation.Required),
		validation.Field(&m.ModelName, validation.Required),
	)
}

func NewEntity(r *http.Request) *domains.Product {
	m := new(domains.Product)
	m.Name = r.PostFormValue("name")
	if r.PostFormValue("description") != "" {
		m.Description = new(string)
		*m.Description = r.PostFormValue("description")
	}
	return m
}

func NewEntityPart(parts textParts) *domains.Product {
	m := new(domains.Product)
	m.Name = parts["name"]
	if parts["description"] != "" {
		m.Description = new(string)
		*m.Description = parts["description"]
	}
	return m
}
