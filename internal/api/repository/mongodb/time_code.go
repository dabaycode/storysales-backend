package mongodb

import (
	"context"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type TimeCodeRepo struct {
	db *mongo.Collection
}

func NewTimeCodeRepo(db *mongo.Database) *TimeCodeRepo {
	return &TimeCodeRepo{
		db: db.Collection(CollectionTimeCodes),
	}
}

func (r *TimeCodeRepo) CreateTimeCode(ctx context.Context, input model.TimeCode) (primitive.ObjectID, error) {
	id, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}
	return id.InsertedID.(primitive.ObjectID), nil
}

func (r *TimeCodeRepo) UpdateTimeCodeByID(ctx context.Context, input model.TimeCodeUseInput) (*model.TimeCode, error) {
	var timeCode model.TimeCode

	res := r.db.FindOneAndUpdate(ctx,
		bson.M{"_id": input.ID, "use": false, "type": input.Type},
		bson.M{"$set": bson.M{"use": true, "updated_at": time.Now()}},
	)
	err := res.Err()
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	err = res.Decode(&timeCode)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	return &timeCode, nil
}

func (r *TimeCodeRepo) FindTimeCodeByCode(ctx context.Context, code string) (*model.TimeCode, error) {
	var timeCode model.TimeCode
	err := r.db.FindOne(ctx, bson.M{"code": code}).Decode(&timeCode)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	return &timeCode, nil
}

func (r *TimeCodeRepo) FindTimeCodeByUser(ctx context.Context, userID primitive.ObjectID) (*model.TimeCode, error) {
	var timeCode model.TimeCode
	err := r.db.FindOne(ctx, bson.M{"user_id": userID}).Decode(&timeCode)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	return &timeCode, nil
}
