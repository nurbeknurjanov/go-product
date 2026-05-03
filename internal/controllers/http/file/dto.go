package file

import (
	"context"
	"encoding/json"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
)

func ValidateEntity(ctx context.Context, m *domains.File) error {
	return validation.ValidateStructWithContext(ctx, m,
		validation.Field(&m.OriginalFileName, validation.Required),
		validation.Field(&m.ModelName, validation.Required),
		validation.Field(&m.ModelId, validation.Required),
	)
}

func NewEntity(r *http.Request, fileHeader *multipart.FileHeader) (*domains.File, error) {
	modelId, _ := strconv.Atoi(r.PostFormValue("modelId"))
	parts := strings.Split(fileHeader.Filename, ".")

	m := &domains.File{
		OriginalFileName: fileHeader.Filename,
		ModelName:        r.PostFormValue("modelName"),
		ModelId:          modelId,
		FileName:         uuid.New().String() + "." + parts[len(parts)-1],
	}
	json.Unmarshal([]byte(r.PostFormValue("data")), &m.Data)

	return m, nil
}
