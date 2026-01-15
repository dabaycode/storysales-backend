package service

import (
	"context"
	"time"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ShortService struct {
	shortRepo repository.Shorts
}

func NewShortService(shortRepo repository.Shorts) *ShortService {
	return &ShortService{
		shortRepo: shortRepo,
	}
}

func (s *ShortService) ShortCreate(ctx context.Context, userID primitive.ObjectID, input *model.ShortInputCreate) (*model.ShortResponse, error) {
	input.CreatorID = userID
	currentTime := time.Now()
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	shortObjectID, err := s.shortRepo.ShortCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	shortResponse := &model.ShortResponse{
		ID:   shortObjectID,
		Data: input.Data,
	}

	return shortResponse, nil
}

func (s *ShortService) ShortFindByID(ctx context.Context, shortID string) (*model.ShortResponse, error) {
	shortObjectID, err := primitive.ObjectIDFromHex(shortID)
	if err != nil {
		return nil, err
	}

	short, err := s.shortRepo.ShortFindByID(ctx, shortObjectID)
	if err != nil {
		return nil, err
	}

	shortResponse := &model.ShortResponse{
		ID:   shortObjectID,
		Data: short.Data,
	}

	return shortResponse, nil
}
