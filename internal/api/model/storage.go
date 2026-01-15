package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type Storage struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	CreatorID primitive.ObjectID `json:"creator_id" bson:"creator_id"`
	Path      string             `json:"path" bson:"path"`
	FileURL   string             `json:"file_url" bson:"file_url"`
	VersionID string             `json:"version_id" bson:"version_id"`
	UploadID  string             `json:"upload_id" bson:"upload_id"`
	ETag      string             `json:"e_tag" bson:"e_tag"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

type StorageInputCreate struct {
	CreatorID primitive.ObjectID `json:"-" bson:"creator_id"`
	FileURL   string             `json:"-" bson:"file_url"`
	Path      string             `form:"path" bson:"-"`
	VersionID *string            `json:"-" bson:"version_id"`
	UploadID  string             `json:"-" bson:"upload_id"`
	ETag      *string            `json:"-" bson:"e_tag"`
	CreatedAt time.Time          `json:"-" bson:"created_at"`
	UpdatedAt time.Time          `json:"-" bson:"updated_at"`
}

type StorageInputUpdate struct {
	CreatorID primitive.ObjectID `json:"-" bson:"creator_id,omitempty"`
	FileURL   *string            `json:"-" bson:"file_url,omitempty"`
	Path      string             `form:"path" bson:"-,omitempty"`
	VersionID *string            `json:"-" bson:"version_id,omitempty"`
	UploadID  *string            `json:"-" bson:"upload_id,omitempty"`
	ETag      *string            `json:"-" bson:"e_tag,omitempty"`
	UpdatedAt time.Time          `json:"-" bson:"updated_at,omitempty"`
}

type StorageIDInput struct {
	ID primitive.ObjectID `json:"id" bson:"_id,omitempty"`
}

type StorageResponse struct {
	ID      primitive.ObjectID `json:"id"`
	FileURL string             `json:"file_url"`
}
