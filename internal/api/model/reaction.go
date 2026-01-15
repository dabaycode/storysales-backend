package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReactionType string

const (
	ReactionTypeUnknown    ReactionType = ""
	ReactionTypeOpen       ReactionType = "open"
	ReactionTypeClick      ReactionType = "click"
	ReactionTypeDuration   ReactionType = "duration"
	ReactionTypeImpression ReactionType = "impression"
	ReactionTypeAnswer     ReactionType = "answer"
	ReactionTypeNext       ReactionType = "next"
	ReactionTypeBack       ReactionType = "back"
	ReactionTypeClose      ReactionType = "close"
	ReactionTypeStart      ReactionType = "start"
	ReactionTypeFinish     ReactionType = "finish"
)

type Reaction struct {
	ID        primitive.ObjectID `json:"id"                 bson:"_id"                ch:"reaction_id"`
	OwnerID   primitive.ObjectID `json:"-"                  bson:"owner_id"           ch:"owner_id"`
	AppID     primitive.ObjectID `json:"-"                  bson:"app_id"             ch:"app_id"`
	GroupID   primitive.ObjectID `json:"group_id"           bson:"group_id"           ch:"group_id"       binding:"required"`
	StoryID   primitive.ObjectID `json:"story_id,omitempty" bson:"story_id,omitempty" ch:"story_id"`
	WidgetID  string             `json:"widget_id"          bson:"widget_id"          ch:"widget_id"      binding:"required"`
	UserID    string             `json:"user_id"            bson:"user_id"            ch:"user_id"`
	Type      ReactionType       `json:"type"               bson:"type"               ch:"reaction_type"  binding:"required"`
	Value     string             `json:"value"              bson:"value"              ch:"reaction_value"`
	Locale    string             `json:"locale"             bson:"locale"             ch:"locale"         binding:"required"`
	Country   string             `json:"country"            bson:"country"            ch:"country"`
	Device    string             `json:"device"             bson:"device"             ch:"device"`
	OS        string             `json:"os"                 bson:"os"                 ch:"os"`
	CreatedAt time.Time          `json:"created_at"         bson:"created_at"         ch:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"         bson:"updated_at"         ch:"inserted_at"`
}

type ReactionTransition struct {
	ID        primitive.ObjectID `json:"id"                 bson:"_id"`
	OwnerID   primitive.ObjectID `json:"-"                  bson:"owner_id"`
	AppID     primitive.ObjectID `json:"-"                  bson:"app_id"`
	GroupID   primitive.ObjectID `json:"group_id"           bson:"group_id"            binding:"required"`
	StoryID   primitive.ObjectID `json:"story_id,omitempty" bson:"story_id,omitempty"`
	WidgetID  string             `json:"widget_id"          bson:"widget_id"           binding:"required"`
	UserID    string             `json:"user_id"            bson:"user_id"`
	Type      ReactionType       `json:"type"               bson:"type"                binding:"required"`
	Value     interface{}        `json:"value"              bson:"value"`
	Locale    string             `json:"locale"             bson:"locale"              binding:"required"`
	Country   string             `json:"country"            bson:"country"`
	Device    string             `json:"device"             bson:"device"`
	OS        string             `json:"os"                 bson:"os"`
	CreatedAt time.Time          `json:"created_at"         bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"         bson:"updated_at"`
}

type ReactionCh struct {
	ID        string    `json:"id"                 bson:"_id"                ch:"reaction_id"`
	OwnerID   string    `json:"-"                  bson:"owner_id"           ch:"owner_id"`
	AppID     string    `json:"-"                  bson:"app_id"             ch:"app_id"`
	GroupID   string    `json:"group_id"           bson:"group_id"           ch:"group_id"       binding:"required"`
	StoryID   string    `json:"story_id,omitempty" bson:"story_id,omitempty" ch:"story_id"`
	WidgetID  string    `json:"widget_id"          bson:"widget_id"          ch:"widget_id"      binding:"required"`
	UserID    string    `json:"user_id"            bson:"user_id"            ch:"user_id"`
	Type      string    `json:"type"               bson:"type"               ch:"reaction_type"  binding:"required"`
	Value     string    `json:"value"              bson:"value"              ch:"reaction_value"`
	Locale    string    `json:"locale"             bson:"locale"             ch:"locale"         binding:"required"`
	Country   string    `json:"country"            bson:"country"            ch:"country"`
	Device    string    `json:"device"             bson:"device"             ch:"device"`
	OS        string    `json:"os"                 bson:"os"                 ch:"os"`
	CreatedAt time.Time `json:"created_at"         bson:"created_at"         ch:"created_at"`
	UpdatedAt time.Time `json:"updated_at"         bson:"updated_at"         ch:"inserted_at"`
}

// Represents the input of a create reaction request
// @Description Reaction Create
type ReactionInputCreate struct {
	OwnerID  primitive.ObjectID `json:"-"         bson:"owner_id"`
	AppID    primitive.ObjectID `json:"-"         bson:"app_id"`
	GroupID  primitive.ObjectID `json:"group_id"  bson:"group_id"       binding:"required"`
	StoryID  primitive.ObjectID `json:"story_id"  bson:"story_id"`
	WidgetID string             `json:"widget_id" bson:"widget_id"`
	UserID   string             `json:"user_id"   bson:"user_id"        binding:"required"`
	Type     ReactionType       `json:"type"      bson:"type"`
	Value    string             `json:"value"     bson:"value"`
	Locale   string             `json:"locale"    bson:"locale"         binding:"required"`
	// Country code in ISO 3166-1 alpha-2 format
	Country string `json:"country"   bson:"country"      example:"us, ru, de"`
	// Device type
	Device string `json:"device"          bson:"device"  example:"mobile, tablet, desktop"`
	// OS name.
	OS        string    `json:"os"        bson:"os"      example:"Windows, Linux, MacOS, Android, iOS"`
	CreatedAt time.Time `json:"-"         bson:"created_at"`
	UpdatedAt time.Time `json:"-"         bson:"updated_at"`
}

type ReactionFindBy struct {
	WidgetID string       `json:"widget_id" bson:"widget_id"`
	Type     ReactionType `json:"type"      bson:"type"`
}

type StatisticCountStruct struct {
	Value string `ch:"value"`
	Count uint64 `ch:"count"`
}
