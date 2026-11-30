package hello

import (
	"encoding/json"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
)

func (h *HelloHttpHandler) Manual() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query() //map

		m := map[string]any{
			"someparam": r.PathValue("someparam"),
			"getparam":  query.Get("getparam"),
			"tags":      query["tag"],
			//"filter.a":  query.Get("filter.a"), //gorilla/schema

			"header Content-Type": r.Header.Get("Content-Type"),
			"fullPath":            r.URL.RequestURI(),
			"path":                r.URL.Path,

			//"FormValue.getparam": r.FormValue("getparam"), //не стоит
			//"FormValue.name":     r.FormValue("name"), //не стоит
			"PostFormValue.name": r.PostFormValue("name"),
		}
		json.NewDecoder(r.Body).Decode(&m)

		/*bodyBytes, err := io.ReadAll(r.Body)
		fmt.Println(string(bodyBytes)) //name=alan
		*/

		/*reader, header, _ := r.FormFile("file")
		reader, _ = header.Open() // не надо еще один открывать
		defer reader.Close()
		wf, _ := os.Create(header.Filename)
		defer wf.Close()
		io.Copy(wf, reader)

		r.ParseMultipartForm(10 << 20)
		header := r.MultipartForm.File["file"][0]
		reader, _ := header.Open()
		defer reader.Close()
		wf, _ := os.Create(header.Filename)
		defer wf.Close()
		io.Copy(wf, reader)
		value := r.MultipartForm.Value["name"][0]
		w.Write([]byte(value))

		reader, _ := r.MultipartReader()
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if part.FileName() != "" {
				wf, _ := os.Create(part.FileName())
				defer wf.Close()
				io.Copy(wf, part)
			} else {
				b, _ := io.ReadAll(part)
				w.Write(b)
			}
			part.Close()
		}
		*/

		//render.Text(w, "hei hei", http.StatusOK)
		render.JSON(w, m, http.StatusOK)

		/*
			r.ParseForm() если его сделать, err := r.ParseMultipartForm(10 << 20) // 10 MB max memory
			r.Form //map     // все параметры (GET + POST)
			r.PostForm //map // только POST-параметры
			fmt.Println(r.PostForm["name"])//arr
			fmt.Println(r.PostForm.Get("name")) //string
		*/
		/*for key, values := range r.PostForm {
			for _, value := range values {
				fmt.Printf("field=%s value=%s\n", key, value)
			}
		}*/
	}
}
