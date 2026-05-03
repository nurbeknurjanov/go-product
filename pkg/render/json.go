package render

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/sirupsen/logrus"
	"io"
	"net/http"
)

func JSON(w http.ResponseWriter, body any, statusCode int) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(body)
	if err != nil {
		http.Error(w, "json encode error", http.StatusInternalServerError)
	}
}

func Text(w http.ResponseWriter, body string, statusCode int) {
	w.Header().Set("Content-Type", "text/plain")

	w.WriteHeader(statusCode)

	w.Write([]byte(body))
}

func Text1(w http.ResponseWriter, body string, statusCode int) {
	w.Header().Set("Content-Type", "text/plain")

	w.WriteHeader(statusCode)

	w.Write([]byte("pong1"))

	fmt.Fprintf(w, "%+v", "pong2")

	io.WriteString(w, "pong3")

	bufWriter := &bytes.Buffer{}
	bufWriter.Write([]byte("pong4"))
	bufWriter.WriteString("pong5")
	fmt.Fprintf(bufWriter, "%+v", "pong6")
	w.Write(bufWriter.Bytes())

	bw := bufio.NewWriter(w)
	bw.WriteString("pong7")
	bw.Flush()
}

type ErrorResponse struct {
	Message string `json:"message" extensions:"x-order=0"`
}
type ErrorResponseWithCode struct {
	ErrorResponse
	Code int `json:"code" extensions:"x-order=1"`
}
type ErrorResponseWithFields struct {
	ErrorResponseWithCode
	Fields map[string]string `json:"fields" extensions:"x-order=2"`
}

func Error(w http.ResponseWriter, r *http.Request, err error, statusCode int) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)

	//json marshal error
	if errorValue, isUnmarshalTypeError := err.(*json.UnmarshalTypeError); isUnmarshalTypeError == true {
		json.NewEncoder(w).Encode(ErrorResponseWithFields{
			ErrorResponseWithCode: ErrorResponseWithCode{
				ErrorResponse: ErrorResponse{
					Message: "Following fields has wrong type",
				},
				Code: 422,
			},
			Fields: map[string]string{errorValue.Field: fmt.Sprintf("The field '%s' is wrong type", errorValue.Field)},
		})
		return
	}

	//ozzo validation
	if errorValue, isValidationErrors := err.(validation.Errors); isValidationErrors == true {
		fieldsErrors := map[string]string{}
		for key, value := range errorValue {
			fieldsErrors[key] = value.Error()
		}

		json.NewEncoder(w).Encode(ErrorResponseWithFields{
			ErrorResponseWithCode: ErrorResponseWithCode{
				ErrorResponse: ErrorResponse{
					Message: "Following fields has wrong value",
				},
				Code: 422,
			},
			Fields: fieldsErrors,
		})
		return
	}

	if statusCode >= http.StatusInternalServerError || statusCode >= http.StatusBadRequest {
		path := chi.RouteContext(r.Context()).RoutePattern()
		if path == "" {
			path = "unknown"
		}
		logrus.
			WithFields(logrus.Fields{
				"method": r.Method,
				"path":   path,
				"status": statusCode,
			}).
			//WithField("statusCode", statusCode).
			Errorf("error: %s", err)
	}

	if errors.Is(err, sql.ErrNoRows) {
		errJson, _ := json.Marshal(ErrorResponse{
			Message: ErrHttpResourceNotFound.Error(),
		})
		w.Write(errJson)
		return
	}

	errJson, _ := json.Marshal(ErrorResponse{
		Message: err.Error(),
	})
	w.Write(errJson)
}
