package ability

import (
	"context"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Collaboration interface {
	CheckCollaborationAdmin(ctx context.Context, appID, userID primitive.ObjectID) error
	CheckCollaborationMember(ctx context.Context, appID, userID primitive.ObjectID) error
	CheckCollaboration(ctx context.Context, appID, userID primitive.ObjectID) error
}

func (r *Repo) CheckCollaborationAdmin(ctx context.Context, appID, userID primitive.ObjectID) error {
	collection := r.db.Collection(mongodb.CollectionCollaborations)
	result := collection.FindOne(
		ctx,
		bson.M{
			"app_id":          appID,
			"collaborator_id": userID,
			"role":            model.CollaborationRoleAdmin,
			"status":          model.CollaborationStatusConfirm,
		},
	)

	return result.Err()
}

func (r *Repo) CheckCollaborationMember(ctx context.Context, appID, userID primitive.ObjectID) error {
	collection := r.db.Collection(mongodb.CollectionCollaborations)
	result := collection.FindOne(
		ctx,
		bson.M{
			"app_id":          appID,
			"collaborator_id": userID,
			"role":            model.CollaborationRoleMember,
			"status":          model.CollaborationStatusConfirm,
		},
	)

	return result.Err()
}

func (r *Repo) CheckCollaboration(ctx context.Context, appID, userID primitive.ObjectID) error {
	collection := r.db.Collection(mongodb.CollectionCollaborations)
	result := collection.FindOne(
		ctx,
		bson.M{
			"app_id":          appID,
			"collaborator_id": userID,
			"status":          model.CollaborationStatusConfirm,
		},
	)

	return result.Err()
}
