package mongodb

import (
	"context"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type StorageRepo struct {
	db *mongo.Collection
}

func NewStorageRepo(db *mongo.Database) *StorageRepo {
	return &StorageRepo{
		db: db.Collection(CollectionStorages),
	}
}

func (r *StorageRepo) StorageFindByIDCreatorID(ctx context.Context, id, creatorID primitive.ObjectID) (*model.Storage, error) {
	var storage model.Storage
	err := r.db.FindOne(ctx, bson.M{"_id": id, "creator_id": creatorID}).Decode(&storage)
	if err != nil {
		logrus.Error(err)
	}

	return &storage, err
}

func (r *StorageRepo) StorageCreate(ctx context.Context, input *model.StorageInputCreate) (primitive.ObjectID, error) {
	res, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return res.InsertedID.(primitive.ObjectID), nil
}

func (r *StorageRepo) StorageUpdate(ctx context.Context, id, creatorID primitive.ObjectID, input *model.StorageInputUpdate) error {
	res := r.db.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id, "creator_id": creatorID},
		bson.M{"$set": input},
	)

	err := res.Err()
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *StorageRepo) StorageDelete(ctx context.Context, id, creatorID primitive.ObjectID) error {
	_, err := r.db.DeleteOne(ctx, bson.M{"_id": id, "creator_id": creatorID})
	if err != nil {
		logrus.Error(err)
	}

	return err
}
