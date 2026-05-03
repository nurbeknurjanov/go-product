package domains

import (
	"encoding/json"
	"fmt"
	"os"
)

type RelFile struct {
	ID       int    `json:"id"`
	FileName string `json:"fileName"`
	Url      string `json:"url"`
}

func (r *RelFile) SetUrl() {
	r.Url = fmt.Sprintf("%s/%s/%s", os.Getenv("BACKEND_URL"), "public/product", r.FileName)
}

func (r *RelFile) ToFileEntity() *File {
	return &File{
		ID:       r.ID,
		FileName: r.FileName, //для удаления
		Url:      r.Url,      //особо не надо
	}
}

func (r *RelFile) UnmarshalJSON(data []byte) error {
	type Alias RelFile

	var clone Alias
	if err := json.Unmarshal(data, &clone); err != nil {
		return fmt.Errorf("RelFile.UnmarshalJSON: %w", err)
	}

	*r = RelFile(clone)
	r.SetUrl()
	return nil
}

/*func (r RelFile) MarshalJSON() ([]byte, error) {
	clone := map[string]interface{}{}
	clone["id"] = r.ID
	clone["url"] = r.Url

	return json.Marshal(clone)
}*/

/*
func (r RelFile) MarshalJSON() ([]byte, error) {
	type Alias RelFile
	clone := Alias(r)
	return json.Marshal(clone)
}
*/
