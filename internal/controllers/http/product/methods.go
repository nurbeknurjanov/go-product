package product

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/schema"
	"github.com/nurbeknurjanov/go-product/internal/adapters/product"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"io"
	"net/http"
	"strconv"
)

var decoder = schema.NewDecoder()

// CreateWithFile
// @Summary CreateProductWithFile
// @Tags products
// @Description Create product with file
// @Accept multipart/form-data
// @Produce json
// @Param   name        formData string true  "Name"
// @Param   description formData string true  "Description"
// @Param   file        formData file   false "Image file"
// @Success 200 {object} domains.Product
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /product/create-with-file [post]

type (
	textParts map[string]string
)

func (h *ProductHttpHandler) CreateWithFile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Ограничим размер (например 10 MB)
		const maxUploadSize = 10 << 20 // 10 MB
		r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

		mr, err := r.MultipartReader()
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		var (
			textFields = textParts{}
		)

		var fileModels []*domains.File
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				render.Error(w, r, err, http.StatusBadRequest)
				return
			}

			//this is text field, because part.FileName() is empty
			if part.FileName() == "" {
				bytesData, _ := io.ReadAll(part)
				textFields[part.FormName()] = string(bytesData)
				part.Close()
				continue
			}

			fm, _ := NewFileEntity(part, textFields["data"])
			if err := ValidateFileEntity(r.Context(), fm); err != nil {
				render.Error(w, r, err, http.StatusBadRequest)
				return
			}
			//fm.FileReader = io.NopCloser(part)
			fileModels = append(fileModels, fm)
		}

		m := NewEntityPart(textFields)
		if err := ValidateEntity(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		if err := h.productSvc.CreateWithFiles(r.Context(), m, fileModels); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, m, http.StatusOK)
	}
}

func (h *ProductHttpHandler) CreateWithFileClassic() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Ограничим размер (например 10 MB)
		const maxUploadSize = 10 << 20 // 10 MB
		r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

		// Парсим multipart
		if err := r.ParseMultipartForm(maxUploadSize); err != nil {
			render.Error(w, r, fmt.Errorf("parsing multipart: %w", err), http.StatusBadRequest)
			return
		}
		defer r.MultipartForm.RemoveAll()

		//r.MultipartForm.File → карта файлов (map[string][]*multipart.FileHeader)
		//r.MultipartForm.Value → карта обычных полей формы (map[string][]string)
		//fileReader, fileHeader, err := r.FormFile("file")

		files := r.MultipartForm.File["files"]
		if len(files) == 0 {
			/*render.Error(w, r, errors.New("no files uploaded"), http.StatusBadRequest)
			return*/
		}
		var fileModels []*domains.File
		for _, fileHeader := range files {
			fm, _ := NewFileEntity(fileHeader, r.PostFormValue("data")) //r.MultipartForm.Value["data"]
			if err := ValidateFileEntity(r.Context(), fm); err != nil {
				render.Error(w, r, err, http.StatusBadRequest)
				return
			}
			fileModels = append(fileModels, fm)
		}

		m := NewEntity(r)
		if err := ValidateEntity(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}
		if err := h.productSvc.CreateWithFiles(r.Context(), m, fileModels); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, m, http.StatusOK)
	}
}

// Create
// @Summary CreateProduct
// @Tags products
// @Description Create product
// @Accept json
// @Produce json
// @Param   inputBody body domains.Product true "body params"
// @Success 200 {object} domains.Product
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /product [post]
func (h *ProductHttpHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := new(domains.Product)

		if err := json.NewDecoder(r.Body).Decode(m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateEntity(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.productSvc.Create(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		render.JSON(w, m, http.StatusOK)
	}
}

// Get
// @Summary GetProduct
// @Tags products
// @Description Get product
// @Accept json
// @Produce json
// @Param   id  path int true "ID of product" example(1)
// @Success 200 {object} domains.Product
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /product/{id} [get]
func (h *ProductHttpHandler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		//id := r.URL.Query().Get("id")
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.productSvc.Get(ctx, ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Update
// @Summary UpdateProduct
// @Tags products
// @Description Update product
// @Accept json
// @Produce json
// @Param   id        path int true "ID of product" example(1)
// @Param   inputBody body product.ProductInputOptional true "body params"
// @Success 200 {object} domains.Product
// @Failure 400,404,422 {object} render.ErrorResponseWithFields
// @Failure 500 {object} render.ErrorResponse
// @Router /product/{id} [put]
func (h *ProductHttpHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		i := new(product.ProductInputOptional)
		if err := json.NewDecoder(r.Body).Decode(i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := ValidateInputOptional(r.Context(), i); err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.productSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.productSvc.Update(r.Context(), m, i); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// Delete
// @Summary DeleteProduct
// @Tags products
// @Description Delete product
// @Accept json
// @Produce json
// @Param   id  path int true "ID of product" example(1)
// @Success 200 {object} domains.Product
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500 {object} render.ErrorResponse
// @Router /product/{id} [delete]
func (h *ProductHttpHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		m, err := h.productSvc.Get(r.Context(), ID)
		if err != nil {
			render.Error(w, r, err, http.StatusBadRequest)
			return
		}

		if err := h.productSvc.Delete(r.Context(), m); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, m, http.StatusOK)
	}
}

// List
// @Summary ListProducts
// @Tags products
// @Description List products
// @Accept json
// @Produce json
// @Param   pageNumber query int false "Page number" example(0)
// @Param   pageSize   query int false "Page size" example(12)
// @Param   id         query int false "ID"
// @Param   name       query string false "Name"
// @Param   description       query string false "Description"
// @Success 200     {object} db.List[domains.Product]
// @Failure 400,404 {object} render.ErrorResponse
// @Failure 500     {object} render.ErrorResponse
// @Router /product [get]
func (h *ProductHttpHandler) List() http.HandlerFunc {
	_ = &db.List[*domains.Product]{}
	return func(w http.ResponseWriter, r *http.Request) {
		p := &db.PaginationRequest{PageSize: 12}
		s := &db.Sort{}
		f := &product.ProductFilter{}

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

		response, err := h.productSvc.List(r.Context(), f, s, p)
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.JSON(w, response, http.StatusOK)
	}
}
