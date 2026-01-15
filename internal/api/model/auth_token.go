package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// DB STRUCTS

type AuthToken struct {
	ID             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID         primitive.ObjectID `json:"user_id" bson:"user_id" binding:"required"`
	RefreshToken   string             `json:"refresh_token" bson:"refresh_token" binding:"required"`
	Fingerprint    string             `json:"fingerprint" bson:"fingerprint"`
	ExpirationTime time.Time          `json:"expiration_time" bson:"expiration_time" binding:"required"`
	CreatedAt      time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at" bson:"updated_at"`
}

// API STRUCTS

type AuthTokenRefreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type AuthTokenRefreshAndUserInput struct {
	RefreshToken string             `json:"refresh_token" binding:"required"`
	UserID       primitive.ObjectID `json:"user_id" binding:"required"`
}

type AuthTokenResponse struct {
	AccessToken    string    `json:"access_token" binding:"required"`
	RefreshToken   string    `json:"refresh_token" binding:"required"`
	ExpirationTime time.Time `json:"expiration_time" binding:"required"`
}

type AuthTokenWithUserResponse struct {
	User           *UserResponse `json:"user" binding:"required"`
	AccessToken    string        `json:"access_token" binding:"required"`
	RefreshToken   string        `json:"refresh_token" binding:"required"`
	ExpirationTime time.Time     `json:"expiration_time" binding:"required"`
}
