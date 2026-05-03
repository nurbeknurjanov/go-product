package types

import "net/http"

type ResponseWriterExtended struct {
	http.ResponseWriter
	Status int
}

func (w *ResponseWriterExtended) WriteHeader(code int) {
	w.Status = code
	w.ResponseWriter.WriteHeader(code)
}
