package mongodb

import (
	"context"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ShortRepo struct {
	db *mongo.Collection
}

func NewShortRepo(db *mongo.Database) *ShortRepo {
	return &ShortRepo{
		db: db.Collection(CollectionShorts),
	}
}

func (r *ShortRepo) ShortFindByID(ctx context.Context, id primitive.ObjectID) (*model.Short, error) {
	var short model.Short
	err := r.db.FindOne(ctx, bson.M{"_id": id}).Decode(&short)
	if err != nil {
		logrus.Error(err)
	}

	return &short, err
}

func (r *ShortRepo) ShortCreate(ctx context.Context, input *model.ShortInputCreate) (primitive.ObjectID, error) {
	res, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return res.InsertedID.(primitive.ObjectID), nil
}
