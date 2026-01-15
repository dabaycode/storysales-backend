package service

import (
	"context"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type UserService struct {
	userRepo repository.Users
}

func NewUserService(repos repository.Users) *UserService {
	return &UserService{
		userRepo: repos,
	}
}

func (s *UserService) WhoAmI(ctx context.Context, userID primitive.ObjectID) (*model.UserWhoAmIResponse, error) {
	return s.userRepo.UserWhoAmI(ctx, userID)
}

func (s *UserService) UpdateUserFullName(ctx context.Context, userID primitive.ObjectID, input *model.UserUpdateFullNameRequest) error {
	filter := bson.M{
		"_id": userID,
	}

	update := bson.M{
		"$set": bson.M{
			"full_name":  input.FullName,
			"updated_at": time.Now(),
		},
	}

	return s.userRepo.UpdateUser(ctx, &filter, &update)
}
