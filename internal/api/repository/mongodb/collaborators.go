package mongodb

import (
	"context"
	"errors"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type CollaborationRepo struct {
	db *mongo.Collection
}

func NewCollaborationRepo(db *mongo.Database) *CollaborationRepo {
	return &CollaborationRepo{
		db: db.Collection(CollectionCollaborations),
	}
}

func (r *CollaborationRepo) CollaborationIndex(ctx context.Context, appID primitive.ObjectID) ([]model.Collaboration, error) {
	collaborations := make([]model.Collaboration, 0)

	cursor, err := r.db.Find(ctx, bson.M{"app_id": appID})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return collaborations, nil
		}

		logrus.Error(err)
		return collaborations, err
	}

	if err := cursor.All(ctx, &collaborations); err != nil {
		return collaborations, nil
	}

	return collaborations, nil

}

func (r *CollaborationRepo) CollaborationCreate(ctx context.Context, input *model.CollaborationInputCreate) (primitive.ObjectID, error) {
	currentTime := time.Now()
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	res, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return res.InsertedID.(primitive.ObjectID), nil
}

func (r *CollaborationRepo) CollaborationUpdate(ctx context.Context, appID, id primitive.ObjectID, input *model.CollaborationInputUpdate) error {
	input.UpdatedAt = time.Now()

	_, err := r.db.UpdateOne(
		ctx,
		bson.M{"_id": id, "app_id": appID},
		bson.M{"$set": input},
	)

	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *CollaborationRepo) CollaborationDelete(ctx context.Context, appID, id primitive.ObjectID) error {
	_, err := r.db.DeleteOne(ctx, bson.M{"_id": id, "app_id": appID})
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *CollaborationRepo) CollaborationUpdateCollaboratorID(ctx context.Context, email string, userID primitive.ObjectID) error {
	filter := bson.M{"collaborator_email": email}

	update := bson.M{
		"$set": bson.M{
			"collaborator_id": userID,
			"updated_at":      time.Now(),
		},
	}

	_, err := r.db.UpdateMany(
		ctx,
		filter,
		update,
	)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}

	return err
}

func (r *CollaborationRepo) CollaborationShow(ctx context.Context, appID, id primitive.ObjectID, status model.CollaborationStatus) (*model.Collaboration, error) {
	var collaboration model.Collaboration
	err := r.db.FindOne(
		ctx,
		bson.M{"_id": id, "app_id": appID, "status": status},
	).Decode(&collaboration)

	if err != nil {
		logrus.Error(err)
	}

	return &collaboration, err
}

func (r *CollaborationRepo) CollaborationWhere(ctx context.Context, filter *bson.M) ([]model.Collaboration, error) {
	collaborations := make([]model.Collaboration, 0)

	cursor, err := r.db.Find(ctx, &filter)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return collaborations, nil
		}

		logrus.Error(err)
		return collaborations, err
	}

	if err := cursor.All(ctx, &collaborations); err != nil {
		return collaborations, nil
	}

	return collaborations, nil
}

func (r *CollaborationRepo) CollaboratorsCount(ctx context.Context, filter *bson.M) (int64, error) {
	count, err := r.db.CountDocuments(ctx, &filter)
	if err != nil {
		logrus.Error(err)
	}

	return count, err
}
