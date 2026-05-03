package file

type FileFilter struct {
	ID        *int           `json:"id"`
	ModelName *string        `json:"modelName"`
	ModelId   *int           `json:"modelId"`
	FileName  *string        `json:"fileName"`
	Data      map[string]any `json:"data"`
}
