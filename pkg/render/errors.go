package render

import "errors"

var (
	ErrHttpResourceNotFound = errors.New("Resource not found")
	ErrHttpNotAuthorized    = errors.New("Not authorized")
	ErrHttpForbidden        = errors.New("Forbidden")
)
