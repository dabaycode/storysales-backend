package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DB STRUCTS

type UserRole string

const (
	UserRoleAdmin  UserRole = "admin"
	UserRoleMember UserRole = "member"
)

type UserMauNotificationStage int

const (
	/// User has not reached the MAU limit
	UserMauNotificationStageNone UserMauNotificationStage = 0
	/// User is close to reaching the MAU limit
	UserMauNotificationStageWarning UserMauNotificationStage = 1
	/// User has reached the MAU limit
	UserMauNotificationStageAlert UserMauNotificationStage = 2
)

type User struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Email      string             `json:"email" bson:"email" binding:"required"`
	FullName   string             `json:"full_name" bson:"full_name" binding:"required"`
	Password   string             `json:"password" bson:"password" binding:"required"`
	Confirm    bool               `json:"confirm" bson:"confirm"`
	Role       UserRole           `json:"role" bson:"role"`
	CustomerID string             `json:"customer_id" bson:"customer_id"`
	CreatedAt  time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at" bson:"updated_at"`

	PriceID            string `json:"price_id" bson:"price_id"`
	SubscriptionID     string `json:"subscription_id" bson:"subscription_id"`
	SubscriptionStatus string `json:"subscription_status" bson:"subscription_status"`
	SubscriptionStart  *int64 `json:"subscription_start" bson:"subscription_start"`
	SubscriptionFinish *int64 `json:"subscription_finish" bson:"subscription_finish"`

	MauLimit             uint64                   `json:"mau_limit" bson:"mau_limit"`
	MauUsage             uint64                   `json:"mau_usage" bson:"mau_usage"`
	MauNotificationStage UserMauNotificationStage `json:"mau_notification_stage" bson:"mau_notification_stage"`
	MauNotificationDate  time.Time                `json:"mau_notification_date" bson:"mau_notification_date"`
}

// API STRUCTS
type UserEmailInput struct {
	Email string `json:"email" binding:"required,email,max=64"`
}

type UserSignUpInput struct {
	Email                string `json:"email"     binding:"required,email,max=64"`
	FullName             string `json:"full_name" bson:"full_name" binding:"required"`
	Confirm              bool   `json:"-"         bson:"confirm"`
	Password             string `json:"password"  binding:"required,min=8,max=64"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required,min=8,max=64"`
}

type UserSignInInput struct {
	Email    string `json:"email"    binding:"required,email,max=64"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

type UserNewPasswordInput struct {
	Code     string `json:"code"     binding:"required,min=8,max=8"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

type UserPasswordInput struct {
	ID       primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Password string             `json:"password" binding:"required,min=8,max=64"`
}

type UserEmailConfirmInput struct {
	ID primitive.ObjectID `json:"id" bson:"_id"`
}

type UserResponse struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	FullName   string             `json:"full_name" bson:"full_name" binding:"required"`
	Role       UserRole           `json:"role" bson:"role"`
	CustomerID string             `json:"customer_id" bson:"customer_id"`
}

type UserWhoAmIResponse struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Email     string             `json:"email" bson:"email"`
	FullName  string             `json:"full_name" bson:"full_name"`
	Confirm   bool               `json:"confirm" bson:"confirm"`
	Role      UserRole           `json:"role" bson:"role"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`

	PriceID            string `json:"price_id" bson:"price_id"`
	SubscriptionID     string `json:"subscription_id" bson:"subscription_id"`
	SubscriptionStatus string `json:"subscription_status" bson:"subscription_status"`
	SubscriptionStart  *int64 `json:"subscription_start" bson:"subscription_start"`
	SubscriptionFinish *int64 `json:"subscription_finish" bson:"subscription_finish"`
	CustomerID         string `json:"customer_id" bson:"customer_id"`

	MauLimit int `json:"mau_limit" bson:"mau_limit"`
	MauUsage int `json:"mau_usage" bson:"mau_usage"`
}

type UserIDWithSubscriptionStatus struct {
	ID                 primitive.ObjectID `json:"id" bson:"id"`
	SubscriptionStatus string             `json:"subscription_status" bson:"subscription_status"`
}

type UserUpdateFullNameRequest struct {
	FullName string `json:"full_name" bson:"full_name" binding:"required"`
}
