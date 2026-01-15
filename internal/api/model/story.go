package model

import (
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StoryStatus string

const (
	StoryStatusActive      StoryStatus = "active"
	StoryStatusDraft       StoryStatus = "draft"
	StoryStatusUnpublished StoryStatus = "unpublished"
)

type History struct {
	StoryData   *StoryDataHistory `json:"story_data" bson:"story_data,omitempty" swaggertype:"StoryDataHistory"`
	PublishedAt *time.Time        `json:"published_at" bson:"published_at"`
}

type StoryDataHistory struct {
	Background json.RawMessage   `json:"background" bson:"background" swaggertype:"object"`
	Widgets    []json.RawMessage `json:"widgets"    bson:"widgets"    swaggertype:"array,object"`
}

type StoryData struct {
	ID                 primitive.ObjectID `json:"-"          bson:"_id,omitempty"`
	Background         json.RawMessage    `json:"background" bson:"background" swaggertype:"object"`
	Status             StoryStatus        `json:"status"     bson:"status"`
	Widgets            []json.RawMessage  `json:"widgets"    bson:"widgets"    swaggertype:"array,object"`
	IsHidden           bool               `json:"is_hidden"  bson:"is_hidden"`
	StartTime          *time.Time         `json:"start_time" bson:"start_time"`
	EndTime            *time.Time         `json:"end_time"   bson:"end_time"`
	IsSyncDesignActive bool               `json:"is_sync_design_active" bson:"is_sync_design_active"`
	History            *History           `json:"history"    bson:"history"    swaggertype:"object"`
	Locale             string             `json:"-"          bson:"locale"`
	StoryID            primitive.ObjectID `json:"-"          bson:"story_id"`
}

type Story struct {
	ID        primitive.ObjectID `json:"id"         bson:"_id,omitempty"`
	CreatorID primitive.ObjectID `json:"creator_id" bson:"creator_id"`
	GroupID   primitive.ObjectID `json:"group_id"   bson:"group_id"`
	Position  int                `json:"position"   bson:"position"`
	LayerData json.RawMessage    `json:"layer_data" bson:"layer_data,omitempty" swaggertype:"object"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

type StoryInputCreate struct {
	ID        primitive.ObjectID   `json:"id"         bson:"_id,omitempty"`
	CreatorID primitive.ObjectID   `json:"-"          bson:"creator_id"`
	GroupID   primitive.ObjectID   `json:"-"          bson:"group_id"`
	Position  int                  `json:"position"   bson:"position"`
	StoryData map[string]StoryData `json:"story_data" bson:"-"`
	LayerData json.RawMessage      `json:"layer_data" bson:"layer_data,omitempty" swaggertype:"object"`
	CreatedAt time.Time            `json:"-"          bson:"created_at"`
	UpdatedAt time.Time            `json:"-"          bson:"updated_at"`
}

type StoryInputUpdate struct {
	Position  *int                 `json:"position"   bson:"position,omitempty"`
	StoryData map[string]StoryData `json:"story_data" bson:"-"`
	LayerData json.RawMessage      `json:"layer_data" bson:"layer_data,omitempty" swaggertype:"object"`
	UpdatedAt time.Time            `json:"-"          bson:"updated_at"`
}

type StoryGroupIDInput struct {
	GroupID primitive.ObjectID `json:"-" bson:"group_id"`
}

type StoryStatistic struct {
	Actions          uint                        `json:"actions"`
	Views            uint                        `json:"views"`
	Next             uint                        `json:"next"`
	Back             uint                        `json:"back"`
	Close            uint                        `json:"close"`
	Duration         float64                     `json:"duration"`
	Interactions     map[string]*WidgetStatistic `json:"interactions"`
	Start            uint                        `json:"start"`
	Finish           uint                        `json:"finish"`
	CompletionRate   float64                     `json:"complition_rate"`
	TimeOfCompletion float64                     `json:"time_of_complition"`
}

type WidgetStatistic struct {
	Reactions uint            `json:"reactions"`
	Variants  map[string]uint `json:"variants"`
}

type StoryAPIResponse struct {
	ID        primitive.ObjectID   `json:"id"         bson:"_id,omitempty"`
	CreatorID primitive.ObjectID   `json:"creator_id" bson:"creator_id"`
	GroupID   primitive.ObjectID   `json:"group_id"   bson:"group_id"`
	Position  int                  `json:"position"   bson:"position"`
	StoryData map[string]StoryData `json:"story_data" bson:"story_data"           swaggertype:"map[string]StoryData"`
	LayerData json.RawMessage      `json:"layer_data" bson:"layer_data,omitempty" swaggertype:"object"`
	Statistic *StoryStatistic      `json:"statistic"  bson:"-"                    swaggertype:"StoryStatistic"`
	CreatedAt time.Time            `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time            `json:"updated_at" bson:"updated_at"`
}

type StorySDKResponse struct {
	ID        primitive.ObjectID `json:"id"         bson:"_id,omitempty"`
	CreatorID primitive.ObjectID `json:"creator_id" bson:"creator_id"`
	GroupID   primitive.ObjectID `json:"group_id"   bson:"group_id"`
	Position  int                `json:"position"   bson:"position"`
	StoryData StoryData          `json:"story_data" bson:"-"`
	LayerData json.RawMessage    `json:"layer_data" bson:"layer_data,omitempty" swaggertype:"object"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

type StoryUpdateStatusesRequest struct {
	Status StoryStatus `json:"status" bson:"status" binding:"required"`
	Locale string      `json:"locale" bson:"locale" binding:"required"`
}
