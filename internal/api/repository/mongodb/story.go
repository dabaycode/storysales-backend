package mongodb

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type StoryRepo struct {
	storyCollection *mongo.Collection
	dataCollection  *mongo.Collection
}

func NewStoryRepo(db *mongo.Database) *StoryRepo {
	return &StoryRepo{
		storyCollection: db.Collection(CollectionStories),
		dataCollection:  db.Collection(CollectionStoryData),
	}
}

func makeLookupStage() bson.D {
	return bson.D{{
		Key: "$lookup",
		Value: bson.M{
			"from":         CollectionStoryData, // The collection to join with
			"localField":   "_id",               // Local field in the current collection
			"foreignField": "story_id",          // Foreign field in the joined collection
			"as":           "story_data",        // Alias for the joined results
		},
	}}
}

func makeMapStage() bson.D {
	return bson.D{{
		Key: "$addFields",
		Value: bson.M{
			"story_data": bson.M{
				"$arrayToObject": bson.M{
					"$map": bson.M{
						"input": "$story_data", // Input array
						"as":    "item",        // Variable name for each item
						"in": bson.M{
							"k": "$$item.locale", // Key for the object
							"v": "$$item",        // Value for the object
						},
					},
				},
			},
		},
	}}
}

func (r *StoryRepo) StoryIndex(ctx context.Context, groupID primitive.ObjectID) ([]model.StoryAPIResponse, error) {
	stories := make([]model.StoryAPIResponse, 0)

	pipeline := mongo.Pipeline{
		// Match documents with the given group ID
		{
			{Key: "$match", Value: bson.M{"group_id": groupID}},
		},

		// Lookup story data
		makeLookupStage(),

		// Add fields to transform story_data into a hashmap
		makeMapStage(),
	}

	cursor, err := r.storyCollection.Aggregate(ctx, pipeline)
	// .Find(ctx, bson.M{"group_id": groupID})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return stories, nil
		}

		logrus.Error(err)
		return stories, err
	}

	if err := cursor.All(ctx, &stories); err != nil {
		return stories, nil
	}

	return stories, nil
}

func (r *StoryRepo) StoryCreate(ctx context.Context, input *model.StoryInputCreate) (primitive.ObjectID, error) {
	currentTime := time.Now()
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	storyData := input.StoryData
	delete(input.StoryData, "story_data")

	res, err := r.storyCollection.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	objectID := res.InsertedID.(primitive.ObjectID)

	if len(storyData) > 0 {
		err = r.StoryDataCreate(ctx, objectID, storyData)
		if err != nil {
			logrus.Error(err)
		}
	}

	return objectID, nil
}

func (r *StoryRepo) StoryUpdate(ctx context.Context, id primitive.ObjectID, input *model.StoryInputUpdate) error {
	input.UpdatedAt = time.Now()

	storyData := input.StoryData
	delete(input.StoryData, "story_data")

	_, err := r.storyCollection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": input},
	)
	if err != nil {
		logrus.Error(err)
	}

	if len(storyData) > 0 {
		err = r.StoryDataUpdate(ctx, id, storyData)
		if err != nil {
			logrus.Error(err)
		}
	}

	return err
}

func (r *StoryRepo) StoryDelete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.storyCollection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		logrus.Error(err)
	}
	_, err = r.dataCollection.DeleteMany(ctx, bson.M{"story_id": id})
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *StoryRepo) StoryShow(ctx context.Context, id primitive.ObjectID) (*model.StoryAPIResponse, error) {
	var story model.StoryAPIResponse
	pipeline := mongo.Pipeline{
		// Match documents with the given ID
		{
			{Key: "$match", Value: bson.M{"_id": id}},
		},
		makeLookupStage(),
		makeMapStage(),
	}

	cursor, err := r.storyCollection.Aggregate(ctx, pipeline)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if cursor.Next(ctx) {
		if err := cursor.Decode(&story); err != nil {
			logrus.Error(err)
			return nil, err
		}
	}

	return &story, err
}

func (r *StoryRepo) StoryUpdates(ctx context.Context, filter *bson.M, update *bson.M) error {
	_, err := r.storyCollection.UpdateMany(ctx, filter, update)

	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *StoryRepo) StoryDataIndex(ctx context.Context, storyID primitive.ObjectID) (map[string]model.StoryData, error) {
	storyData := make(map[string]model.StoryData)
	list := make([]model.StoryData, 0)
	cursor, err := r.dataCollection.Find(ctx, bson.M{"story_id": storyID})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return storyData, nil
		}

		logrus.Error(err)
		return storyData, err
	}
	err = cursor.All(ctx, &list)
	if err != nil {
		return storyData, err
	}
	for _, data := range list {
		storyData[data.Locale] = data
	}
	return storyData, nil
}

func (r *StoryRepo) StoryDataShow(ctx context.Context, storyID primitive.ObjectID, locale string) (*model.StoryData, error) {
	var storyData model.StoryData
	err := r.dataCollection.FindOne(
		ctx,
		bson.M{"story_id": storyID, "locale": locale},
	).Decode(&storyData)

	if err != nil {
		logrus.Error(err)
	}
	return &storyData, err
}

func (r *StoryRepo) StoryDataCreate(ctx context.Context, storyID primitive.ObjectID, storyData map[string]model.StoryData) error {
	bulkInsert := make([]mongo.WriteModel, 0)
	for locale, data := range storyData {
		data.StoryID = storyID
		data.Locale = locale
		bulkInsert = append(bulkInsert, mongo.NewInsertOneModel().SetDocument(data))
	}
	_, err := r.dataCollection.BulkWrite(ctx, bulkInsert)
	if err != nil {
		logrus.Error(err)
	}
	return err
}

func (r *StoryRepo) StoryDataUpdate(ctx context.Context, storyID primitive.ObjectID, storyData map[string]model.StoryData) error {
	bulkUpdate := make([]mongo.WriteModel, 0)
	for locale, data := range storyData {
		data.StoryID = storyID
		data.Locale = locale
		bulkUpdate = append(bulkUpdate, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"story_id": storyID, "locale": locale}).
			SetUpdate(bson.M{"$set": data}).
			SetUpsert(true))
	}
	_, err := r.dataCollection.BulkWrite(ctx, bulkUpdate)
	if err != nil {
		logrus.Error(err)
	}
	return err
}

func (r *StoryRepo) StoryDataUpdateWithLanguage(ctx context.Context, storyID primitive.ObjectID, data model.StoryData, locale string) error {
	data.StoryID = storyID
	data.Locale = locale
	update := mongo.NewUpdateOneModel().
		SetFilter(bson.M{"story_id": storyID, "locale": locale}).
		SetUpdate(bson.M{"$set": data}).
		SetUpsert(true)

	_, err := r.dataCollection.BulkWrite(ctx, []mongo.WriteModel{update})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			// If no document exists, create a new one
			_, err = r.dataCollection.InsertOne(ctx, data)
			if err != nil {
				logrus.Error(err)
				return err
			}
		} else {
			logrus.Error(err)
			return err
		}
	}
	return nil
}

func (r *StoryRepo) UpdateStatusesByLocale(ctx context.Context, groupID primitive.ObjectID, storyStatus, locale string) error {
	storyIDs, err := r.storyIDs(ctx, []primitive.ObjectID{groupID})
	if err != nil {
		logrus.Error(err)
		return err
	}
	filter := bson.M{
		"story_id": bson.M{"$in": storyIDs},
		"locale":   locale,
	}
	update := bson.M{
		"$set": bson.M{
			"status": storyStatus,
		},
	}
	_, err = r.dataCollection.UpdateMany(ctx, filter, update)
	if err != nil {
		logrus.Error(err)
	}
	return err
}

func (r *StoryRepo) UpdateStatusesToActiveByLocale(ctx context.Context, groupID primitive.ObjectID, locale string) error {
	currentTime := time.Now()
	storyIDs, err := r.storyIDs(ctx, []primitive.ObjectID{groupID})
	if err != nil {
		logrus.Error(err)
		return err
	}

	filter := bson.M{
		"story_id": bson.M{"$in": storyIDs},
		"locale":   locale,
	}

	pipeline := mongo.Pipeline{
		bson.D{{
			Key: "$set",
			Value: bson.M{
				"status": model.StoryStatusActive,
				"background": bson.M{
					"$ifNull": []interface{}{"$history.story_data.background", "$background"},
				},
				"widgets": bson.M{
					"$ifNull": []interface{}{"$history.story_data.widgets", "$widgets"},
				},
				"history.published_at": &currentTime,
			},
		}},
		bson.D{{
			Key:   "$unset",
			Value: "history.story_data",
		}},
	}

	_, err = r.dataCollection.UpdateMany(ctx, filter, pipeline)
	if err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}

func (r *StoryRepo) DeactivateStories(ctx context.Context, groupIDs []primitive.ObjectID) (int64, error) {
	storyIDs, err := r.storyIDs(ctx, groupIDs)
	if err != nil {
		logrus.Error(err)
		return 0, err
	}
	filter := bson.M{
		"story_id": bson.M{"$in": storyIDs},
		"status":   model.StoryStatusActive,
	}
	return r.replaceStatuses(ctx, filter, model.StoryStatusUnpublished)
}

func (r *StoryRepo) ActivateStories(ctx context.Context, groupIDs []primitive.ObjectID) (int64, error) {
	storyIDs, err := r.storyIDs(ctx, groupIDs)
	if err != nil {
		logrus.Error(err)
		return 0, err
	}
	filter := bson.M{
		"story_id": bson.M{"$in": storyIDs},
		"status":   model.StoryStatusUnpublished,
	}
	return r.replaceStatuses(ctx, filter, model.StoryStatusActive)
}

func (r *StoryRepo) ActivateAllStories(ctx context.Context) (int64, error) {
	filter := bson.M{"status": model.StoryStatusUnpublished}
	return r.replaceStatuses(ctx, filter, model.StoryStatusActive)
}

func (r *StoryRepo) storyIDs(ctx context.Context, groupIDs []primitive.ObjectID) ([]primitive.ObjectID, error) {
	storyIDs := make([]primitive.ObjectID, 0)

	cursor, err := r.storyCollection.Find(ctx, bson.M{"group_id": bson.M{"$in": groupIDs}})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return storyIDs, nil
		}

		logrus.Error(err)
		return storyIDs, err
	}

	for cursor.Next(ctx) {
		var story model.Story
		if err := cursor.Decode(&story); err != nil {
			logrus.Error(err)
			return storyIDs, err
		}
		storyIDs = append(storyIDs, story.ID)
	}

	return storyIDs, nil
}

func (r *StoryRepo) replaceStatuses(ctx context.Context, filter bson.M, to model.StoryStatus) (int64, error) {
	update := bson.M{"$set": bson.M{"status": to}}
	result, err := r.dataCollection.UpdateMany(ctx, filter, update)
	return result.ModifiedCount, err
}
