package domains

import (
	"fmt"
	"io"
	"os"
)

type FileType string

const (
	FILE_TYPE_IMAGES FileType = "images"
	FILE_TYPE_IMAGE  FileType = "image"
)

type File struct {
	ID        int            `json:"id" extensions:"x-order=0"`
	ModelName string         `json:"modelName" db:"model_name" extensions:"x-order=1"`
	ModelId   int            `json:"modelId" db:"model_id" extensions:"x-order=2"`
	Data      map[string]any `json:"data" extensions:"x-order=3"`

	OriginalFileName string `json:"originalFileName" db:"original_file_name" extensions:"x-order=4"`
	FileName         string `json:"fileName" db:"file_name" extensions:"x-order=5"`
	Url              string `json:"url" extensions:"x-order=6"`

	CreatedAt string `json:"createdAt" db:"created_at" extensions:"x-order=7"`
	UpdatedAt string `json:"updatedAt" db:"updated_at" extensions:"x-order=8"`

	FileReader io.Reader `json:"-"`
}

func (f *File) SetUrl() {
	f.Url = fmt.Sprintf("%s/%s/%s", os.Getenv("BACKEND_URL"), "public/product", f.FileName)
}

func (f *File) ToRelFileEntity() *RelFile {
	return &RelFile{
		ID:       f.ID,
		FileName: f.FileName,
		Url:      f.Url,
	}
}
