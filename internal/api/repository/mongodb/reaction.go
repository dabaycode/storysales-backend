package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ReactionRepo struct {
	db *mongo.Collection
}

func NewReactionRepo(db *mongo.Database) *ReactionRepo {
	return &ReactionRepo{
		db: db.Collection(CollectionReactions),
	}
}
func (r *ReactionRepo) ReactionCreate(ctx context.Context, input *model.ReactionInputCreate) error {
	currentTime := time.Now()
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	_, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *ReactionRepo) GetStatistics(ctx context.Context, query bson.M, options ...*options.FindOptions) ([]model.Reaction, error) {
	reactions := make([]model.Reaction, 0)

	cursor, err := r.db.Find(ctx, query, options...)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return reactions, nil
		}

		logrus.Error(err)
		return reactions, err
	}

	transition := make([]model.ReactionTransition, 0)

	if err := cursor.All(ctx, &transition); err != nil {
		return reactions, err
	}

	failedTransitions := 0
	for _, t := range transition {
		var valueAsString string
		switch v := t.Value.(type) {
		case string:
			valueAsString = v // already a string
		case int, int32, int64, float32, float64, bool:
			// Convert other types to string
			valueAsString = fmt.Sprintf("%v", v)
		default:
			// Handle types that cannot be converted to string, e.g., struct, map, etc.
			logrus.Warnf("Unable to convert Value of type %T to string: %v. ID: %v", t.Value, t.Value, t.ID)
			failedTransitions++
			continue
		}

		reactions = append(reactions, model.Reaction{
			ID:        t.ID,
			OwnerID:   t.OwnerID,
			AppID:     t.AppID,
			GroupID:   t.GroupID,
			StoryID:   t.StoryID,
			WidgetID:  t.WidgetID,
			UserID:    t.UserID,
			Type:      t.Type,
			Value:     valueAsString,
			Locale:    t.Locale,
			Country:   t.Country,
			Device:    t.Device,
			OS:        t.OS,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
		})
	}
	if failedTransitions > 0 {
		logrus.Warnf("Failed to convert %d Value(s) to string", failedTransitions)
	}

	return reactions, nil
}

func (r *ReactionRepo) Delete(ctx context.Context, query bson.M) error {
	_, err := r.db.DeleteMany(ctx, query)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}

		logrus.Error(err)
		return err
	}

	return err
}
