package file

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/gorilla/schema"
	"github.com/nurbeknurjanov/go-product/internal/adapters/file"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
	"strconv"
)

var decoder = schema.NewDecoder()

// Create
// @Summary CreateFile
// @Tags files
// @Description Create file with file
// @Accept multipart/form-data
// @Produce json
// @Param   modelName   formData string true  "Model name"
// @Param   modelId     formData int    true  "Model ID"
// @Param   data        formData string false "Data JSON"
// @Param   file        formData file   false "File"
// @Success 200 {object} domains.File
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /file [post]
func (h *FileHttpHandler) Create() http.HandlerFunc {
	_ = &domains.File{}
	return func(w http.ResponseWriter, r *http.Request) {
		// Ограничим размер (например 10 MB)
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

		// Парсим multipart
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			render.Error(w, r, fmt.Errorf("parsing multipart: %w", err), http.StatusBadRequest)
			return
		}

		/*for key, values := range r.MultipartForm.Value {
			for _, value := range values {
				fmt.Printf("field=%s value=%s\n", key, value)
			}
		}
		for fieldName, files := range r.MultipartForm.File {
			for _, fileHeader := range files {
				fmt.Printf("file field=%s name=%s size=%d\n",
					fieldName,
					fileHeader.Filename,
					fileHeader.Size,
				)
		        // Получаем ридер для файла
		        file, err := fileHeader.Open()
			}
		}*/

		fileReader, fileHeader, err := r.FormFile("file")
		if err != nil {
			//err != http.ErrMissingFile
			render.Error(w, r, validation.Errors{"file": validation.ErrEmpty}, http.StatusBadRequest)
			return
		}
		defer fileReader.Close()

		m, _ := NewEntity(r, fileHeader)
		if err := ValidateEntity(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.fileSvc.Create(r.Context(), m, fileReader); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, m, http.StatusOK)
	}
}

// Get
// @Summary GetFile
// @Tags files
// @Description Get file
// @Accept json
// @Produce json
// @Param   id  path int true "ID of file" example(1)
// @Success 200 {object} domains.File
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /file/{id} [get]
func (h *FileHttpHandler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.fileSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Delete
// @Summary DeleteFile
// @Tags files
// @Description Delete file
// @Accept json
// @Produce json
// @Param   id  path int true "ID of file" example(1)
// @Success 200 {object} domains.File
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /file/{id} [delete]
func (h *FileHttpHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.fileSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.fileSvc.Delete(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// List
// @Summary ListFiles
// @Tags files
// @Description List files
// @Accept json
// @Produce json
// @Param   pageNumber query int false "Page number" example(0)
// @Param   pageSize   query int false "Page size" example(12)
// @Param   id         query int false "ID"
// @Param   name       query string false "Name"
// @Param   description       query string false "Description"
// @Success 200     {object} db.List[domains.File]
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500     {object} render.ErrorResponse
// @Router /file [get]
func (h *FileHttpHandler) List() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := &db.PaginationRequest{PageSize: 12}
		s := &db.Sort{}
		f := &file.FileFilter{}

		decoder.IgnoreUnknownKeys(true)

		query := r.URL.Query()
		if err := decoder.Decode(p, query); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(s, query); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(f, query); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		response, err := h.fileSvc.List(r.Context(), f, s, p)
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, response, http.StatusOK)
	}
}
