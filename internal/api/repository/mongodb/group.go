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

type GroupRepo struct {
	db *mongo.Collection
}

func NewGroupRepo(db *mongo.Database) *GroupRepo {
	return &GroupRepo{
		db: db.Collection(CollectionGroups),
	}
}

func (r *GroupRepo) GroupIndex(ctx context.Context, query bson.M) ([]model.Group, error) {
	groups := make([]model.Group, 0)

	cursor, err := r.db.Find(ctx, query)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return groups, nil
		}

		logrus.Error(err)
		return groups, err
	}

	if err := cursor.All(ctx, &groups); err != nil {
		return groups, nil
	}

	return groups, nil
}

func (r *GroupRepo) GroupCreate(ctx context.Context, input *model.GroupInputCreate) (primitive.ObjectID, error) {
	res, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return res.InsertedID.(primitive.ObjectID), nil
}

func (r *GroupRepo) GroupShow(ctx context.Context, id primitive.ObjectID) (*model.Group, error) {
	var group model.Group
	err := r.db.FindOne(ctx, bson.M{"_id": id}).Decode(&group)
	if err != nil {
		logrus.Error(err)
	}

	return &group, err
}

func (r *GroupRepo) GroupUpdate(ctx context.Context, id primitive.ObjectID, input *model.GroupInputUpdate) error {
	_, err := r.db.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": &input},
	)
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *GroupRepo) GroupDelete(ctx context.Context, appObjectID, groupObjectID primitive.ObjectID) error {
	_, err := r.db.DeleteOne(ctx, bson.M{"_id": groupObjectID, "app_id": appObjectID})
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *GroupRepo) GroupWhere(ctx context.Context, filter *bson.M) ([]model.Group, error) {
	groups := make([]model.Group, 0)

	cursor, err := r.db.Find(ctx, &filter)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return groups, nil
		}

		logrus.Error(err)
		return groups, err
	}

	if err := cursor.All(ctx, &groups); err != nil {
		return groups, nil
	}

	return groups, nil
}

func (r *GroupRepo) GroupUpdates(ctx context.Context, filter, update *bson.M) error {
	_, err := r.db.UpdateMany(ctx, filter, update)

	if err != nil {
		logrus.Error(err)
	}

	return err
}
