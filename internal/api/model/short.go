package model

import (
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type Short struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	CreatorID primitive.ObjectID `json:"creator_id" bson:"creator_id"`
	Data      json.RawMessage    `json:"data" bson:"data" swaggertype:"object"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

type ShortInputCreate struct {
	CreatorID primitive.ObjectID `json:"-"    bson:"creator_id"`
	Data      json.RawMessage    `json:"data" bson:"data" swaggertype:"object"`
	CreatedAt time.Time          `json:"-"    bson:"created_at"`
	UpdatedAt time.Time          `json:"-"    bson:"updated_at"`
}

type ShortIDInput struct {
	ID primitive.ObjectID `json:"id" bson:"_id,omitempty"`
}

type ShortResponse struct {
	ID   primitive.ObjectID `json:"id"   bson:"_id"`
	Data json.RawMessage    `json:"data" bson:"data" swaggertype:"object"`
}
