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

type AuthTokenRepo struct {
	db *mongo.Collection
}

func NewAuthTokenRepo(db *mongo.Database) *AuthTokenRepo {
	return &AuthTokenRepo{
		db: db.Collection(CollectionAuthTokens),
	}
}

func (r *AuthTokenRepo) CreateAuthToken(ctx context.Context, input model.AuthToken) (primitive.ObjectID, error) {
	authToken, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return authToken.InsertedID.(primitive.ObjectID), nil
}

func (r *AuthTokenRepo) FindAuthToken(ctx context.Context, input model.AuthTokenRefreshAndUserInput) (model.AuthToken, error) {
	var authToken model.AuthToken
	err := r.db.FindOne(ctx, bson.M{"refresh_token": input.RefreshToken, "user_id": input.UserID}).Decode(&authToken)
	if err != nil {
		logrus.Error(err)
	}

	return authToken, err
}

func (r *AuthTokenRepo) FindAuthTokenByRefreshToken(ctx context.Context, refreshToken string) (model.AuthToken, error) {
	var authToken model.AuthToken
	err := r.db.FindOne(ctx, bson.M{"refresh_token": refreshToken}).Decode(&authToken)
	if err != nil {
		logrus.Error(err)
	}

	return authToken, err
}

func (r *AuthTokenRepo) UpdateAuthToken(ctx context.Context, input model.AuthToken) error {
	_, err := r.db.UpdateOne(
		ctx,
		bson.M{"_id": input.ID, "user_id": input.UserID},
		bson.M{
			"$set": bson.M{
				"refresh_token":   input.RefreshToken,
				"expiration_time": input.ExpirationTime,
				"updated_at":      input.UpdatedAt,
			},
		},
	)

	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *AuthTokenRepo) UpdateExpirationTimeAllAuthToken(ctx context.Context, userID primitive.ObjectID) error {
	currentTime := time.Now()
	_, err := r.db.UpdateMany(
		ctx,
		bson.M{"user_id": userID, "expiration_time": bson.M{"$gt": currentTime}},
		bson.M{"$set": bson.M{"expiration_time": time.Now(), "updated_at": currentTime}},
	)

	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *AuthTokenRepo) DeleteAuthToken(ctx context.Context, input model.AuthTokenRefreshAndUserInput) error {
	_, err := r.db.DeleteOne(ctx, bson.M{"user_id": input.UserID, "refresh_token": input.RefreshToken})
	if err != nil {
		logrus.Error(err)
		return err
	}
	return nil
}
