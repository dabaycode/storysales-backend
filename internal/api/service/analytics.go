package service

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AnalyticsService struct {
	usersRepo              repository.Users
	reactionsRepo          repository.Reactions
	appsRepo               repository.Apps
	reactionsStatisticRepo repository.ReactionsStatistic
}

func NewAnalyticsService(usersRepo repository.Users, reactionsRepo repository.Reactions, appsRepo repository.Apps, reactionsStatisticRepo repository.ReactionsStatistic) *AnalyticsService {
	return &AnalyticsService{
		usersRepo:              usersRepo,
		reactionsRepo:          reactionsRepo,
		appsRepo:               appsRepo,
		reactionsStatisticRepo: reactionsStatisticRepo,
	}
}

func (s *AnalyticsService) UsersByUser(ctx context.Context, userID primitive.ObjectID, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error) {
	return s.reactionsStatisticRepo.ActiveUsersByOwner(ctx, userID.Hex(), startDate, endDate, period)
}

func (s *AnalyticsService) UsersByApp(ctx context.Context, appID primitive.ObjectID, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error) {
	return s.reactionsStatisticRepo.ActiveUsersByApp(ctx, appID.Hex(), startDate, endDate, period)
}

func (s *AnalyticsService) AppsByUser(ctx context.Context, userID primitive.ObjectID, startDate, endDate time.Time) (*model.AnalyticsApps, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *AnalyticsService) ReportByApp(ctx context.Context, appID primitive.ObjectID, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error) {
	return s.reactionsStatisticRepo.ReportByApp(ctx, appID.Hex(), startDate, endDate, unit)
}

func (s *AnalyticsService) ReportByOwner(ctx context.Context, ownerID primitive.ObjectID, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error) {
	return s.reactionsStatisticRepo.ReportByOwner(ctx, ownerID.Hex(), startDate, endDate, unit)
}

func (s *AnalyticsService) WidgetsByStory(ctx context.Context, storyID primitive.ObjectID, startDate, endDate time.Time) (map[string]*model.WidgetStatistic, error) {
	stat, err := s.reactionsStatisticRepo.WidgetsByStory(ctx, storyID.Hex(), startDate, endDate)
	if err != nil {
		return nil, err
	}

	result := make(map[string]*model.WidgetStatistic)

	for _, s := range stat {
		if result[s.WidgetID] == nil {
			result[s.WidgetID] = &model.WidgetStatistic{
				Variants:  make(map[string]uint),
				Reactions: 0,
			}
		}
		if s.Value != "" {
			result[s.WidgetID].Variants[s.Value] = uint(s.Total)
		}
		result[s.WidgetID].Reactions += uint(s.Total)
	}

	return result, nil
}
