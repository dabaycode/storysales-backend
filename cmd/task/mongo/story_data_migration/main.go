package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type History struct {
	StoryData   *StoryDataHistory `json:"story_data" bson:"story_data,omitempty"`
	PublishedAt *time.Time        `json:"published_at" bson:"published_at"`
}

type StoryDataHistory struct {
	Background json.RawMessage   `json:"background" bson:"background"`
	Widgets    []json.RawMessage `json:"widgets"    bson:"widgets"`
}

type StoryData struct {
	Background         json.RawMessage   `json:"background" bson:"background"`
	Status             StoryStatus       `json:"status"     bson:"status"`
	Widgets            []json.RawMessage `json:"widgets"    bson:"widgets"`
	IsHidden           bool              `json:"is_hidden"  bson:"is_hidden"`
	StartTime          *time.Time        `json:"start_time" bson:"start_time"`
	EndTime            *time.Time        `json:"end_time"   bson:"end_time"`
	IsSyncDesignActive bool              `json:"is_sync_design_active" bson:"is_sync_design_active"`
	History            *History          `json:"history"    bson:"history"`
}

type NewStoryData struct {
	Background         json.RawMessage    `json:"background" bson:"background"`
	Status             StoryStatus        `json:"status"     bson:"status"`
	Widgets            []json.RawMessage  `json:"widgets"    bson:"widgets"`
	IsHidden           bool               `json:"is_hidden"  bson:"is_hidden"`
	StartTime          *time.Time         `json:"start_time" bson:"start_time"`
	EndTime            *time.Time         `json:"end_time"   bson:"end_time"`
	IsSyncDesignActive bool               `json:"is_sync_design_active" bson:"is_sync_design_active"`
	History            *History           `json:"history"    bson:"history"`
	Locale             string             `json:"locale"     bson:"locale"`
	StoryID            primitive.ObjectID `json:"story_id"   bson:"story_id"`
}

type Story struct {
	ID        primitive.ObjectID   `json:"id"         bson:"_id,omitempty"`
	CreatorID primitive.ObjectID   `json:"creator_id" bson:"creator_id"`
	GroupID   primitive.ObjectID   `json:"group_id"   bson:"group_id"`
	StoryData map[string]StoryData `json:"story_data" bson:"story_data,omitempty"`
	CreatedAt time.Time            `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time            `json:"updated_at" bson:"updated_at"`
}

type StoryStatus string

const (
	StoryStatusActive      StoryStatus = "active"
	StoryStatusDraft       StoryStatus = "draft"
	StoryStatusUnpublished StoryStatus = "unpublished"
)

func main() {
	cfg, err := prepare.Config()
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}

	db, err := prepare.Mongo(cfg.MongoConfig)
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}

	storyDataCollection := db.Collection(mongodb.CollectionStoryData)
	storyCollection := db.Collection(mongodb.CollectionStories)
	usersCollection := db.Collection(mongodb.CollectionUsers)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create indexes
	if err := createIndexes(ctx, storyDataCollection); err != nil {
		logrus.Fatalf("Failed to create indexes: %v", err)
	}

	if err := addAdditionalUserIndex(ctx, usersCollection); err != nil {
		logrus.Fatalf("Failed to create indexes: %v", err)
	}

	// Migrate data
	cursor, err := storyCollection.Find(ctx, bson.M{})
	if err != nil {
		logrus.Fatalf("Failed to fetch stories: %v", err)
	}
	defer cursor.Close(ctx)

	var stories []Story
	if err = cursor.All(ctx, &stories); err != nil {
		logrus.Fatalf("Failed to decode stories: %v", err)
	}

	insertGroup := []interface{}{}
	bulkSize := 1000
	for _, story := range stories {
		for locale, storyData := range story.StoryData {
			newStoryData := NewStoryData{
				Background:         storyData.Background,
				Status:             storyData.Status,
				Widgets:            storyData.Widgets,
				IsHidden:           storyData.IsHidden,
				StartTime:          storyData.StartTime,
				EndTime:            storyData.EndTime,
				IsSyncDesignActive: storyData.IsSyncDesignActive,
				History:            storyData.History,
				Locale:             locale,
				StoryID:            story.ID,
			}
			insertGroup = append(insertGroup, newStoryData)

			if len(insertGroup) == bulkSize {
				insertBunch(ctx, storyDataCollection, insertGroup)
				insertGroup = []interface{}{}
			}
		}
	}

	if len(insertGroup) > 0 {
		insertBunch(ctx, storyDataCollection, insertGroup)
	}
}

func createIndexes(ctx context.Context, collection *mongo.Collection) error {
	indexModels := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "status", Value: 1}}, // Single field index on `status`
		},
		{
			Keys: bson.D{{Key: "locale", Value: 1}}, // Single field index on `locale`
		},
		{
			Keys: bson.D{{Key: "story_id", Value: 1}}, // Single field index on `story_id`
		},
		{
			Keys: bson.D{{Key: "story_id", Value: 1}, {Key: "locale", Value: 1}}, // Compound index on `story_id` and `locale`
		},
	}

	for _, index := range indexModels {
		_, err := collection.Indexes().CreateOne(ctx, index)
		if err != nil {
			logrus.Errorf("Failed to create index: %v", err)
			return err
		}
	}

	logrus.Info("Indexes created successfully")
	return nil
}

func addAdditionalUserIndex(ctx context.Context, collection *mongo.Collection) error {
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "mau_notification_stage", Value: 1}},
	}

	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		logrus.Errorf("Failed to create index: %v", err)
		return err
	}

	logrus.Info("User collection Index created successfully")
	return nil
}

func insertBunch(ctx context.Context, collection *mongo.Collection, data []interface{}) error {
	result, err := collection.InsertMany(ctx, data)
	if err != nil {
		logrus.Errorf("Failed to insert data: %v", err)
		return err
	}

	logrus.Infof("Inserted %d documents", len(result.InsertedIDs))
	return nil
}
