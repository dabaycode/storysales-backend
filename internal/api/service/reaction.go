package service

import (
	"context"
	"fmt"
	"math"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"go.mongodb.org/mongo-driver/bson"
)

type ReactionService struct {
	reactionRepo          repository.Reactions
	appRepo               repository.Apps
	reactionStatisticRepo repository.ReactionsStatistic
}

func NewReactionService(reactionRepo repository.Reactions, appRepo repository.Apps, reactionStatisticRepo repository.ReactionsStatistic) *ReactionService {
	return &ReactionService{
		reactionRepo:          reactionRepo,
		appRepo:               appRepo,
		reactionStatisticRepo: reactionStatisticRepo,
	}
}

func (s *ReactionService) ReactionCreate(ctx context.Context, input *model.ReactionInputCreate, tokenSDK string) error {
	return s.reactionRepo.ReactionCreate(ctx, input)
}

func (s *ReactionService) ReactionFindBy(ctx context.Context, input *model.ReactionFindBy) (map[string]float64, error) {
	query := bson.M{
		"widget_id": input.WidgetID,
		"type":      input.Type,
	}
	reactions, err := s.reactionRepo.GetStatistics(ctx, query)
	if err != nil {
		return nil, err
	}

	countReactions := float64(len(reactions))
	data := make(map[string]float64)
	for _, r := range reactions {
		data[fmt.Sprintf("%v", r.Value)]++
	}

	for k, v := range data {
		data[k] = math.Round(v / countReactions * 100)
	}

	return data, err
}

func (s *ReactionService) ReactionStatisticFindBy(ctx context.Context, input *model.ReactionFindBy) (map[string]float64, error) {
	totalQuery := fmt.Sprintf("select count(*) from story_reactions where widget_id='%s' and reaction_type='%s'", input.WidgetID, input.Type)
	totalResult, err := s.reactionStatisticRepo.SelectCount(ctx, totalQuery)
	if err != nil {
		return nil, err
	}
	countReactions := float64(totalResult)

	resultReactionsQuery := fmt.Sprintf("select reaction_value as value, count(*) as count  where widget_id='%s' and reaction_type='%s'", input.WidgetID, input.Type)
	reactions, err := s.reactionStatisticRepo.SelectStatisticCount(ctx, resultReactionsQuery)
	if err != nil {
		return nil, err
	}
	data := make(map[string]float64)
	for _, res := range reactions {
		data[res.Value] = math.Round(float64(res.Count) / countReactions * 100)
	}

	return data, nil
}

func (s *ReactionService) ReactionStatisticFindByCreate(ctx context.Context, input *model.ReactionFindBy, val string) (map[string]float64, error) {
	totalQuery := fmt.Sprintf("select count(*) from story_reactions where widget_id='%s' and reaction_type='%s'", input.WidgetID, input.Type)
	totalResult, err := s.reactionStatisticRepo.SelectCount(ctx, totalQuery)
	if err != nil {
		return nil, err
	}
	countReactions := float64(totalResult)
	countReactions++

	resultReactionsQuery := fmt.Sprintf("select reaction_value as value, count(*) as count from story_reactions where widget_id='%s' and reaction_type='%v' group by value", input.WidgetID, input.Type)
	reactions, err := s.reactionStatisticRepo.SelectStatisticCount(ctx, resultReactionsQuery)
	if err != nil {
		return nil, err
	}
	data := make(map[string]float64)
	for _, res := range reactions {
		if res.Value == val {
			data[res.Value] = math.Round(float64(res.Count+1) / countReactions * 100)
		} else {
			data[res.Value] = math.Round(float64(res.Count) / countReactions * 100)
		}
	}

	return data, nil
}
