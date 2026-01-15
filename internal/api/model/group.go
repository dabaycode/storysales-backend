package model

import (
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DB STRUCTS

type GroupType string

const (
	GroupTypeGroup         GroupType = "group"
	GroupTypeOnboarding    GroupType = "onboarding"
	GroupTypeTemplate      GroupType = "template"
	GroupTypeCarousel      GroupType = "carousel"
	GroupTypePreviewWidget GroupType = "preview-widget"
	GroupTypeParentGroup   GroupType = "parent-group"
)

type Group struct {
	ID                  primitive.ObjectID `json:"id"                   bson:"_id,omitempty"`
	ParentID            primitive.ObjectID `json:"parent_id"            bson:"parent_id,omitempty"`
	AppID               primitive.ObjectID `json:"app_id"               bson:"app_id"               binding:"required"`
	UserID              primitive.ObjectID `json:"user_id"              bson:"user_id"              binding:"required"`
	Title               map[string]string  `json:"title"                bson:"title"                binding:"required"`
	Description         map[string]string  `json:"description"          bson:"description"`
	ImageURL            map[string]string  `json:"image_url"            bson:"image_url"            binding:"required"`
	StartTime           string             `json:"start_time"           bson:"start_time"`
	EndTime             string             `json:"end_time"             bson:"end_time"`
	Statistic           *GroupStatistic    `json:"statistic"            bson:"-"`
	TargetLimit         json.RawMessage    `json:"target_limit"         bson:"target_limit"         swaggertype:"object"`
	StaticSegmentation  json.RawMessage    `json:"static_segmentation"  bson:"static_segmentation"  swaggertype:"object"`
	DynamicSegmentation json.RawMessage    `json:"dynamic_segmentation" bson:"dynamic_segmentation" swaggertype:"object"`
	Active              bool               `json:"active"               bson:"active"`
	Type                GroupType          `json:"type"                 bson:"type"`
	Category            string             `json:"category"             bson:"category"`
	Settings            json.RawMessage    `json:"settings"             bson:"settings"             swaggertype:"object"`
	CreatedAt           time.Time          `json:"created_at"           bson:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"           bson:"updated_at"`
}

// API STRUCTS

type GroupInputCreate struct {
	ID                  primitive.ObjectID `json:"-"                    bson:"_id"`
	ParentID            primitive.ObjectID `json:"parent_id"            bson:"parent_id,omitempty"`
	AppID               primitive.ObjectID `json:"-"                    bson:"app_id"`
	UserID              primitive.ObjectID `json:"-"                    bson:"user_id"`
	Title               map[string]string  `json:"title"                bson:"title"                binding:"required"`
	Description         map[string]string  `json:"description"          bson:"description"`
	ImageURL            map[string]string  `json:"image_url"            bson:"image_url"`
	StartTime           string             `json:"start_time"           bson:"start_time"`
	EndTime             string             `json:"end_time"             bson:"end_time"`
	TargetLimit         json.RawMessage    `json:"target_limit"         bson:"target_limit"         swaggertype:"object"`
	StaticSegmentation  json.RawMessage    `json:"static_segmentation"  bson:"static_segmentation"  swaggertype:"object"`
	DynamicSegmentation json.RawMessage    `json:"dynamic_segmentation" bson:"dynamic_segmentation" swaggertype:"object"`
	Active              bool               `json:"active"               bson:"active"`
	Type                GroupType          `json:"type"                 bson:"type"`
	Category            string             `json:"category"             bson:"category"`
	Settings            json.RawMessage    `json:"settings"             bson:"settings"             swaggertype:"object"`
	CreatedAt           time.Time          `json:"-"                    bson:"created_at"`
	UpdatedAt           time.Time          `json:"-"                    bson:"updated_at"`
}

type GroupInputUpdate struct {
	ParentID            primitive.ObjectID `json:"parent_id"            bson:"parent_id,omitempty"`
	Title               map[string]string  `json:"title"                bson:"title,omitempty"`
	Description         map[string]string  `json:"description"          bson:"description"`
	ImageURL            map[string]string  `json:"image_url"            bson:"image_url,omitempty"`
	StartTime           *string            `json:"start_time"           bson:"start_time,omitempty"`
	EndTime             *string            `json:"end_time"             bson:"end_time,omitempty"`
	TargetLimit         json.RawMessage    `json:"target_limit"         bson:"target_limit,omitempty"         swaggertype:"object"`
	StaticSegmentation  json.RawMessage    `json:"static_segmentation"  bson:"static_segmentation,omitempty"  swaggertype:"object"`
	DynamicSegmentation json.RawMessage    `json:"dynamic_segmentation" bson:"dynamic_segmentation,omitempty" swaggertype:"object"`
	Active              *bool              `json:"active"               bson:"active,omitempty"`
	Type                *GroupType         `json:"type"                 bson:"type"`
	Category            string             `json:"category"             bson:"category"`
	Settings            json.RawMessage    `json:"settings"             bson:"settings"                       swaggertype:"object"`
	UpdatedAt           time.Time          `json:"-"                    bson:"updated_at"`
}

type GroupWithStories struct {
	ID                  primitive.ObjectID `json:"id"                   bson:"_id,omitempty"`
	ParentID            primitive.ObjectID `json:"parent_id"            bson:"parent_id,omitempty"`
	AppID               primitive.ObjectID `json:"app_id"               bson:"app_id"               binding:"required"`
	UserID              primitive.ObjectID `json:"user_id"              bson:"user_id"              binding:"required"`
	Title               map[string]string  `json:"title"                bson:"title"                binding:"required"`
	Description         map[string]string  `json:"description"          bson:"description"`
	ImageURL            map[string]string  `json:"image_url"            bson:"image_url"            binding:"required"`
	StartTime           string             `json:"start_time"           bson:"start_time"`
	EndTime             string             `json:"end_time"             bson:"end_time"`
	Statistic           *GroupStatistic    `json:"statistic"            bson:"-"`
	TargetLimit         json.RawMessage    `json:"target_limit"         bson:"target_limit"         swaggertype:"object"`
	StaticSegmentation  json.RawMessage    `json:"static_segmentation"  bson:"static_segmentation"  swaggertype:"object"`
	DynamicSegmentation json.RawMessage    `json:"dynamic_segmentation" bson:"dynamic_segmentation" swaggertype:"object"`
	Active              bool               `json:"active"               bson:"active"`
	Type                GroupType          `json:"type"                 bson:"type"`
	Category            string             `json:"category"             bson:"category"`
	Settings            json.RawMessage    `json:"settings"             bson:"settings"             swaggertype:"object"`
	CreatedAt           time.Time          `json:"created_at"           bson:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"           bson:"updated_at"`
	Stories             []Story            `json:"stories"`
}

type GroupWithStatistics struct {
	ID                  primitive.ObjectID `json:"id"                   bson:"_id,omitempty"`
	ParentID            primitive.ObjectID `json:"parent_id"            bson:"parent_id,omitempty"`
	AppID               primitive.ObjectID `json:"app_id"               bson:"app_id"               binding:"required"`
	UserID              primitive.ObjectID `json:"user_id"              bson:"user_id"              binding:"required"`
	Title               map[string]string  `json:"title"                bson:"title"                binding:"required"`
	Description         map[string]string  `json:"description"          bson:"description"`
	ImageURL            map[string]string  `json:"image_url"            bson:"image_url"            binding:"required"`
	StartTime           string             `json:"start_time"           bson:"start_time"`
	EndTime             string             `json:"end_time"             bson:"end_time"`
	Statistic           *GroupStatistic    `json:"statistic"            bson:"statistic"`
	TargetLimit         json.RawMessage    `json:"target_limit"         bson:"target_limit"         swaggertype:"object"`
	StaticSegmentation  json.RawMessage    `json:"static_segmentation"  bson:"static_segmentation"  swaggertype:"object"`
	DynamicSegmentation json.RawMessage    `json:"dynamic_segmentation" bson:"dynamic_segmentation" swaggertype:"object"`
	Active              bool               `json:"active"               bson:"active"`
	Type                GroupType          `json:"type"                 bson:"type"`
	Category            string             `json:"category"             bson:"category"`
	Settings            json.RawMessage    `json:"settings"             bson:"settings"             swaggertype:"object"`
	CreatedAt           time.Time          `json:"created_at"           bson:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"           bson:"updated_at"`
}

type GroupStatistic struct {
	Open             uint    `json:"open"`
	Impression       uint    `json:"impression"`
	Duration         float64 `json:"duration"`
	Click            uint    `json:"click"`
	Start            uint    `json:"start"`
	Finish           uint    `json:"finish"`
	CompletionRate   float64 `json:"complition_rate"`
	TimeOfCompletion float64 `json:"time_of_complition"`
}

type GroupSDKResponse struct {
	ID                  primitive.ObjectID `json:"id"                   bson:"_id,omitempty"`
	ParentID            primitive.ObjectID `json:"parent_id"            bson:"parent_id,omitempty"`
	AppID               primitive.ObjectID `json:"app_id"               bson:"app_id"               binding:"required"`
	UserID              primitive.ObjectID `json:"user_id"              bson:"user_id"              binding:"required"`
	Title               string             `json:"title"                bson:"title"                binding:"required"`
	Description         string             `json:"description"          bson:"description"`
	ImageURL            string             `json:"image_url"            bson:"image_url"            binding:"required"`
	StartTime           string             `json:"start_time"           bson:"start_time"`
	EndTime             string             `json:"end_time"             bson:"end_time"`
	TargetLimit         json.RawMessage    `json:"target_limit"         bson:"target_limit"         swaggertype:"object"`
	StaticSegmentation  json.RawMessage    `json:"static_segmentation"  bson:"static_segmentation"  swaggertype:"object"`
	DynamicSegmentation json.RawMessage    `json:"dynamic_segmentation" bson:"dynamic_segmentation" swaggertype:"object"`
	Active              bool               `json:"active"               bson:"active"`
	Type                GroupType          `json:"type"                 bson:"type"`
	Category            string             `json:"category"             bson:"category"`
	Settings            json.RawMessage    `json:"settings"             bson:"settings"             swaggertype:"object"`
	CreatedAt           time.Time          `json:"created_at"           bson:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"           bson:"updated_at"`
}
