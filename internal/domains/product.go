package domains

import "time"

const TracerName = "product-tracer"

type Product struct {
	ID          int     `json:"id" extensions:"x-order=0"`
	Name        string  `json:"name" extensions:"x-order=1"`
	Description *string `json:"description" extensions:"x-order=2"`

	Images []*RelFile `json:"image,omitempty" extensions:"x-order=3"`

	CreatedAt time.Time `json:"createdAt" db:"created_at" extensions:"x-order=4"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at" extensions:"x-order=5"`
}
