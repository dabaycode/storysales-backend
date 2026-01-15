package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// DB STRUCTS

type TimeCodeType string

const (
	TimeCodeTypeEmail    TimeCodeType = "email"
	TimeCodeTypePassword TimeCodeType = "password"
)

type TimeCode struct {
	ID             primitive.ObjectID `json:"id"              bson:"_id,omitempty"`
	UserID         primitive.ObjectID `json:"user_id"         bson:"user_id"         binding:"required"`
	Code           string             `json:"code"            bson:"code"            binding:"required"`
	Use            bool               `json:"use"             bson:"use"             binding:"required"`
	Type           TimeCodeType       `json:"type"            bson:"type"            binding:"required"`
	ExpirationTime time.Time          `json:"expiration_time" bson:"expiration_time" binding:"required"`
	CreatedAt      time.Time          `json:"created_at"      bson:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"      bson:"updated_at"`
}

// API STRUCTS

type TimeCodeUseInput struct {
	ID   primitive.ObjectID `json:"id"   bson:"_id"  binding:"required"`
	Use  bool               `json:"use"  bson:"use"  binding:"required"`
	Type TimeCodeType       `json:"type" bson:"type" binding:"required"`
}

type TimeCodeCodeEmailRecovery struct {
	Code      string `json:"code"       bson:"code"       binding:"required"`
	UserEmail string `json:"user_email" bson:"user_email"`
}

type ConfirmEmail struct {
	Code string `json:"code" bson:"code" binding:"required"`
}
