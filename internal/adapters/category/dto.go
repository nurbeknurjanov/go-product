package category

import (
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CategoryInputOptional struct {
	Name        *string         `json:"name" extensions:"x-order=0"`
	Description json.RawMessage `json:"description" extensions:"x-order=1"`
}

type CategoryFilter struct {
	ID          *primitive.ObjectID `json:"id"`
	Name        *string             `json:"name"`
	Description *string             `json:"description"`
}
