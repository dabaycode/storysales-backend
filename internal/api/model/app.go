package model

import (
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DB STRUCTS

type App struct {
	ID             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID         primitive.ObjectID `json:"user_id" bson:"user_id" binding:"required"`
	Title          string             `json:"title" bson:"title"`
	Domain         string             `json:"domain" bson:"domain"`
	IosAppID       string             `json:"ios_app_id" bson:"ios_app_id"`
	AndroidAppID   string             `json:"android_app_id" bson:"android_app_id"`
	Share          bool               `json:"share" bson:"share"`
	SdkToken       string             `json:"sdk_token" bson:"sdk_token"`
	SettingIos     json.RawMessage    `json:"setting_ios" bson:"setting_ios" swaggertype:"object"`
	SettingAndroid json.RawMessage    `json:"setting_android" bson:"setting_android" swaggertype:"object"`
	Settings       json.RawMessage    `json:"settings" bson:"settings" swaggertype:"object"`
	Localization   AppLocalization    `json:"localization" bson:"localization"`
	CreatedAt      time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at" bson:"updated_at"`
	DeactivationAt *time.Time         `json:"-" bson:"deactivation_at"`
	PremiumOwner   *bool              `json:"premium_owner" bson:"-"`
}

type AppShowWithUserData struct {
	ID                 primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID             primitive.ObjectID `json:"user_id" bson:"user_id" binding:"required"`
	CollaborationRole  CollaborationRole  `json:"collaboration_role"`
	Title              string             `json:"title" bson:"title"`
	Domain             string             `json:"domain" bson:"domain"`
	IosAppID           string             `json:"ios_app_id" bson:"ios_app_id"`
	AndroidAppID       string             `json:"android_app_id" bson:"android_app_id"`
	Share              bool               `json:"share" bson:"share"`
	SdkToken           string             `json:"sdk_token" bson:"sdk_token"`
	SettingIos         json.RawMessage    `json:"setting_ios" bson:"setting_ios" swaggertype:"object"`
	SettingAndroid     json.RawMessage    `json:"setting_android" bson:"setting_android" swaggertype:"object"`
	Settings           json.RawMessage    `json:"settings" bson:"settings" swaggertype:"object"`
	Localization       AppLocalization    `json:"localization" bson:"localization"`
	StoriesCount       StoryCount         `json:"stories_count"`
	CollaboratorsCount int                `json:"collaborators_count"`
	CreatedAt          time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at" bson:"updated_at"`
}

type AppLocalization struct {
	Default   string   `json:"default"`
	Languages []string `json:"languages"`
}

// API STRUCTS

type AppInputCreate struct {
	UserID         primitive.ObjectID `json:"-" bson:"user_id"`
	Title          string             `json:"title" bson:"title"`
	Domain         string             `json:"domain" bson:"domain"`
	IosAppID       string             `json:"ios_app_id" bson:"ios_app_id"`
	AndroidAppID   string             `json:"android_app_id" bson:"android_app_id"`
	Share          bool               `json:"share" bson:"share"`
	SdkToken       string             `json:"-" bson:"sdk_token"`
	SettingIos     json.RawMessage    `json:"setting_ios" bson:"setting_ios" swaggertype:"object"`
	SettingAndroid json.RawMessage    `json:"setting_android" bson:"setting_android" swaggertype:"object"`
	Settings       json.RawMessage    `json:"settings" bson:"settings" swaggertype:"object"`
	Localization   AppLocalization    `json:"localization" bson:"localization"`
	CreatedAt      time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at" bson:"updated_at"`
}

type AppInputUpdate struct {
	IosAppID       *string         `json:"ios_app_id" bson:"ios_app_id,omitempty"`
	Title          *string         `json:"title" bson:"title,omitempty"`
	AndroidAppID   *string         `json:"android_app_id" bson:"android_app_id,omitempty"`
	Share          *bool           `json:"share" bson:"share,omitempty"`
	SdkToken       *string         `json:"-" bson:"sdk_token,omitempty"`
	Domain         *string         `json:"domain" bson:"domain,omitempty"`
	SettingIos     json.RawMessage `json:"setting_ios" bson:"setting_ios,omitempty" swaggertype:"object"`
	SettingAndroid json.RawMessage `json:"setting_android" bson:"setting_android,omitempty" swaggertype:"object"`
	Settings       json.RawMessage `json:"settings" bson:"settings" swaggertype:"object"`
	Localization   AppLocalization `json:"localization" bson:"localization"`
	UpdatedAt      time.Time       `json:"updated_at" bson:"updated_at"`
}

type AppIDInput struct {
	ID primitive.ObjectID `json:"id" binding:"required"`
}

type AppStoriesCountResponse struct {
	AppID        primitive.ObjectID `json:"app_id" bson:"app_id" binding:"required"`
	AppTitle     string             `json:"app_title" bson:"app_title" binding:"required"`
	StoriesCount int                `json:"stories_count" bson:"stories_count" binding:"required"`
}

type AppGroupsStories struct {
	AppID   primitive.ObjectID   `bson:"_id"`
	Groups  []primitive.ObjectID `bson:"groups"`
	Stories []primitive.ObjectID `bson:"stories"`
}

type StoryCount struct {
	AllStoriesCount    int `json:"all_stories_count"    bson:"all_stories_count"`
	ActiveStoriesCount int `json:"active_stories_count" bson:"active_stories_count"`
}
