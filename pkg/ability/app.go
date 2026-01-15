package ability

import (
	"context"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type App interface {
	CheckUserCreator(ctx context.Context, appID, userID primitive.ObjectID) error
	CheckUserAdmin(ctx context.Context, appID, userID primitive.ObjectID) error
	CheckUserAdminOrMember(ctx context.Context, appID, userID primitive.ObjectID) error
	CheckReadAbility(ctx context.Context, appID, userID primitive.ObjectID) error
}

func (r *Repo) CheckReadAbility(ctx context.Context, appID, userID primitive.ObjectID) error {
	if err := r.CheckUserCreator(ctx, appID, userID); err == nil {
		return nil
	}

	return r.CheckCollaboration(ctx, appID, userID)
}

func (r *Repo) CheckUserCreator(ctx context.Context, appID, userID primitive.ObjectID) error {
	collection := r.db.Collection(mongodb.CollectionApps)
	result := collection.FindOne(ctx, bson.M{"_id": appID, "user_id": userID})

	return result.Err()
}

func (r *Repo) CheckUserAdmin(ctx context.Context, appID, userID primitive.ObjectID) error {
	if err := r.CheckUserCreator(ctx, appID, userID); err == nil {
		return nil
	}

	return r.CheckCollaborationAdmin(ctx, appID, userID)
}

func (r *Repo) CheckUserAdminOrMember(ctx context.Context, appID, userID primitive.ObjectID) error {
	if err := r.CheckUserAdmin(ctx, appID, userID); err == nil {
		return nil
	}

	return r.CheckCollaborationMember(ctx, appID, userID)
}
