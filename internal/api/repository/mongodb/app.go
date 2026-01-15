package mongodb

import (
	"context"
	"errors"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AppRepo struct {
	db *mongo.Collection
}

func NewAppRepo(db *mongo.Database) *AppRepo {
	return &AppRepo{
		db: db.Collection(CollectionApps),
	}
}

func (r *AppRepo) AppCreate(ctx context.Context, input model.AppInputCreate) (primitive.ObjectID, error) {
	res, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return res.InsertedID.(primitive.ObjectID), nil
}

func (r *AppRepo) AppFindByID(ctx context.Context, id primitive.ObjectID) (model.App, error) {
	var app model.App
	err := r.db.FindOne(ctx, bson.M{"_id": id}).Decode(&app)
	if err != nil {
		logrus.Error(err)
	}

	return app, err
}

func (r *AppRepo) AppFindBySubscriptionID(ctx context.Context, subscriptionID string) (model.App, error) {
	var app model.App
	err := r.db.FindOne(ctx, bson.M{"subscription_id": subscriptionID}).Decode(&app)
	if err != nil {
		logrus.Error(err)
	}

	return app, err
}

func (r *AppRepo) AppWhere(ctx context.Context, filter *bson.M) ([]model.App, error) {
	apps := make([]model.App, 0)

	cursor, err := r.db.Find(ctx, &filter)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return apps, nil
		}

		logrus.Error(err)
		return apps, err
	}

	if err := cursor.All(ctx, &apps); err != nil {
		return apps, err
	}

	return apps, nil
}

func (r *AppRepo) FindAppsByUserID(ctx context.Context, userID primitive.ObjectID) ([]model.App, error) {
	apps := make([]model.App, 0)

	cursor, err := r.db.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return apps, nil
		}

		logrus.Error(err)
		return apps, err
	}

	for cursor.Next(ctx) {
		var app model.App
		if err = cursor.Decode(&app); err != nil {
			logrus.Error(err)
			continue
		}

		apps = append(apps, app)
	}

	return apps, nil
}

func (r *AppRepo) AppUpdate(ctx context.Context, input model.AppInputUpdate, id primitive.ObjectID) error {
	_, err := r.db.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": input},
	)

	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *AppRepo) Update(ctx context.Context, filter, update *bson.M) error {
	_, err := r.db.UpdateMany(ctx, filter, update)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}

		logrus.Error(err)
	}

	return err
}

func (r *AppRepo) AppDelete(ctx context.Context, appID primitive.ObjectID) error {
	_, err := r.db.DeleteOne(ctx, bson.M{"_id": appID})
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *AppRepo) AppFindByTokenSDK(ctx context.Context, tokenSDK string) (model.App, error) {
	var app model.App
	err := r.db.FindOne(ctx, bson.M{"sdk_token": tokenSDK}).Decode(&app)
	if err != nil {
		logrus.Error(err)
	}

	return app, err
}

func (r *AppRepo) StoriesCountByUser(ctx context.Context, userID primitive.ObjectID) ([]model.AppStoriesCountResponse, error) {
	appStoriesCount := make([]model.AppStoriesCountResponse, 0)

	pipeline := []bson.M{
		{
			"$match": bson.M{
				"user_id": userID,
			},
		},
		{
			"$lookup": bson.M{
				"from":         "groups",
				"localField":   "_id",
				"foreignField": "app_id",
				"as":           "groups",
			},
		},
		{
			"$unwind": bson.M{
				"path":                       "$groups",
				"preserveNullAndEmptyArrays": true,
			},
		},
		{
			"$lookup": bson.M{
				"from":         "stories",
				"localField":   "groups._id",
				"foreignField": "group_id",
				"as":           "stories",
			},
		},
		{
			"$unwind": bson.M{
				"path":                       "$stories",
				"preserveNullAndEmptyArrays": true,
			},
		},
		{
			"$group": bson.M{
				"_id": bson.M{
					"app_id":    "$_id",
					"app_title": "$title",
				},
				"stories": bson.M{"$push": "$stories"},
			},
		},
		{
			"$project": bson.M{
				"app_id":        "$_id.app_id",
				"app_title":     "$_id.app_title",
				"stories_count": bson.M{"$size": "$stories"},
			},
		},
		{
			"$sort": bson.M{
				"app_title": 1,
			},
		},
	}

	cursor, err := r.db.Aggregate(ctx, pipeline)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return appStoriesCount, nil
		}

		return appStoriesCount, err
	}

	if err := cursor.All(ctx, &appStoriesCount); err != nil {
		return appStoriesCount, err
	}

	return appStoriesCount, nil
}

func (r *AppRepo) StoriesCountByApp(ctx context.Context, appObjectID primitive.ObjectID) (model.StoryCount, error) {
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"_id": appObjectID,
			},
		},
		{
			"$lookup": bson.M{
				"from":         "groups",
				"localField":   "_id",
				"foreignField": "app_id",
				"as":           "groups",
			},
		},
		{
			"$unwind": "$groups",
		},
		{
			"$lookup": bson.M{
				"from":         "stories",
				"localField":   "groups._id",
				"foreignField": "group_id",
				"as":           "stories",
			},
		},
		{
			"$unwind": "$stories",
		},
		{
			"$lookup": bson.M{
				"from":         "story_data",
				"localField":   "stories._id",
				"foreignField": "story_id",
				"as":           "story_data",
			},
		},
		{
			"$unwind": "$story_data",
		},
		{
			"$group": bson.M{
				"_id":               nil,
				"all_stories_count": bson.M{"$sum": 1},
				"active_stories_count": bson.M{
					"$sum": bson.M{
						"$cond": bson.M{
							"if":   bson.M{"$eq": []string{"$story_data.status", "active"}},
							"then": 1,
							"else": 0,
						},
					},
				},
			},
		},
		{
			"$project": bson.M{
				"_id":                  0,
				"all_stories_count":    1,
				"active_stories_count": 1,
			},
		},
	}

	result := make([]model.StoryCount, 0)

	cursor, err := r.db.Aggregate(ctx, pipeline)
	if err != nil {
		logrus.Error(err)
		return model.StoryCount{}, err
	}

	err = cursor.All(ctx, &result)
	if err != nil {
		return model.StoryCount{}, err
	}

	if len(result) == 0 {
		return model.StoryCount{}, nil
	}

	return result[0], nil
}
