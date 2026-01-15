package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GroupService struct {
	groupRepo              repository.Groups
	reactionsStatisticRepo repository.ReactionsStatistic
	ablt                   *ability.Ability
}

func NewGroupService(groupRepo repository.Groups, reactionsStatisticRepo repository.ReactionsStatistic, ablt *ability.Ability) *GroupService {
	return &GroupService{
		groupRepo:              groupRepo,
		reactionsStatisticRepo: reactionsStatisticRepo,
		ablt:                   ablt,
	}
}

func (s *GroupService) GroupIndex(ctx context.Context, appID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) ([]model.Group, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	groups, err := s.groupRepo.GroupIndex(ctx, bson.M{"app_id": appObjectID})
	if err != nil {
		return nil, err
	}

	if len(groups) == 0 {
		return groups, nil
	}

	var groupIDs []string
	for _, group := range groups {
		groupIDs = append(groupIDs, group.ID.Hex())
	}

	if statistic == "true" {
		stats, err := s.reactionsStatisticRepo.GroupsStatistic(ctx, groupIDs, dateFrom, dateTo)
		if err != nil {
			return nil, err
		}
		dict := make(map[string]*model.AnalyticsGroup)
		for _, stat := range stats {
			dict[stat.GroupID] = &stat
		}

		for i, group := range groups {
			if dict[group.ID.Hex()] != nil {
				grStats := dict[group.ID.Hex()]
				groups[i].Statistic = &model.GroupStatistic{
					Open:       uint(grStats.Open),
					Click:      uint(grStats.Click),
					Impression: uint(grStats.Impression),
					Duration:   grStats.Duration,
				}
			} else {
				groups[i].Statistic = &model.GroupStatistic{}
			}
		}
	}

	for i, group := range groups {
		if sdkAuth {
			groups[i].Title = map[string]string{
				locale: group.Title[locale],
			}

			groups[i].ImageURL = map[string]string{
				locale: group.ImageURL[locale],
			}
		}
	}

	return groups, nil
}

func (s *GroupService) GroupCreate(ctx context.Context, appID string, userID primitive.ObjectID, input *model.GroupInputCreate) (*model.Group, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	if err = s.ablt.App.CheckReadAbility(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return nil, err
	}

	currentTime := time.Now()
	input.ID = primitive.NewObjectID()
	input.AppID = appObjectID
	input.UserID = userID
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	groupID, err := s.groupRepo.GroupCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	return s.groupRepo.GroupShow(ctx, groupID)
}

func (s *GroupService) GroupUpdate(ctx context.Context, appID, groupID string, userID primitive.ObjectID, input *model.GroupInputUpdate) (*model.Group, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	if err = s.ablt.App.CheckReadAbility(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return nil, err
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return nil, err
	}

	input.UpdatedAt = time.Now()

	if err = s.groupRepo.GroupUpdate(ctx, groupObjectID, input); err != nil {
		return nil, err
	}

	return s.groupRepo.GroupShow(ctx, groupObjectID)
}

func (s *GroupService) GroupShow(ctx context.Context, appID, groupID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) (*model.Group, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	if err = s.ablt.App.CheckReadAbility(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return nil, err
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	group, err := s.groupRepo.GroupShow(ctx, groupObjectID)
	if err != nil {
		return nil, err
	}

	if statistic == "true" {
		stats, err := s.reactionsStatisticRepo.GroupsStatistic(ctx, []string{groupID}, dateFrom, dateTo)
		if err != nil {
			return nil, err
		}
		if len(stats) > 0 {
			group.Statistic = &model.GroupStatistic{
				Open:       uint(stats[0].Open),
				Click:      uint(stats[0].Click),
				Impression: uint(stats[0].Impression),
				Duration:   stats[0].Duration,
			}
		} else {
			group.Statistic = &model.GroupStatistic{}
		}
	}

	if sdkAuth {
		group.Title = map[string]string{
			locale: group.Title[locale],
		}

		group.ImageURL = map[string]string{
			locale: group.ImageURL[locale],
		}
	}

	return group, err
}

func (s *GroupService) GroupDelete(ctx context.Context, appID, groupID string, userID primitive.ObjectID) error {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return err
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", appID)
		logrus.Error(err)
		return err
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		return err
	}

	return s.groupRepo.GroupDelete(ctx, appObjectID, groupObjectID)
}

func (s *GroupService) GroupToGroupSDK(group *model.Group, locale string) model.GroupSDKResponse {
	return model.GroupSDKResponse{
		ID:                  group.ID,
		ParentID:            group.ParentID,
		AppID:               group.AppID,
		UserID:              group.UserID,
		Title:               group.Title[locale],
		Description:         group.Description[locale],
		ImageURL:            group.ImageURL[locale],
		StartTime:           group.StartTime,
		EndTime:             group.EndTime,
		TargetLimit:         group.TargetLimit,
		StaticSegmentation:  group.StaticSegmentation,
		DynamicSegmentation: group.DynamicSegmentation,
		Active:              group.Active,
		Type:                group.Type,
		Category:            group.Category,
		Settings:            group.Settings,
		CreatedAt:           group.CreatedAt,
		UpdatedAt:           group.UpdatedAt,
	}
}

func (s *GroupService) GroupTemplateIndex(ctx context.Context) ([]model.Group, error) {
	groupTemplates, err := s.groupRepo.GroupIndex(
		ctx,
		bson.M{
			"app_id": primitive.NilObjectID,
			"type":   model.GroupTypeTemplate,
		},
	)
	if err != nil {
		return nil, err
	}

	return groupTemplates, nil
}

func (s *GroupService) GroupTemplateCreate(ctx context.Context, userID primitive.ObjectID, input *model.GroupInputCreate) (*model.Group, error) {
	currentTime := time.Now()
	input.ID = primitive.NewObjectID()
	input.UserID = userID
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	groupID, err := s.groupRepo.GroupCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	return s.groupRepo.GroupShow(ctx, groupID)
}

func (s *GroupService) GroupTemplateShow(ctx context.Context, groupTemplateID string) (*model.Group, error) {
	groupObjectID, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = errors.New("group id is of invalid type")
		logrus.Error(err)
		return nil, err
	}

	group, err := s.groupRepo.GroupShow(ctx, groupObjectID)
	if err != nil {
		return nil, err
	}

	return group, nil
}

func (s *GroupService) GroupTemplateUpdate(ctx context.Context, groupTemplateID string, input *model.GroupInputUpdate) (*model.Group, error) {
	groupObjectID, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = errors.New("group id is of invalid type")
		logrus.Error(err)
		return nil, err
	}

	input.UpdatedAt = time.Now()

	if err = s.groupRepo.GroupUpdate(ctx, groupObjectID, input); err != nil {
		return nil, err
	}

	return s.groupRepo.GroupShow(ctx, groupObjectID)
}

func (s *GroupService) GroupTemplateDelete(ctx context.Context, groupTemplateID string) error {
	groupObjectID, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = errors.New("group id is of invalid type")
		logrus.Error(err)
		return err
	}

	return s.groupRepo.GroupDelete(ctx, primitive.NilObjectID, groupObjectID)
}

func (s *GroupService) GroupById(ctx context.Context, groupID string) (*model.Group, error) {
	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = errors.New("group id is of invalid type")
		logrus.Error(err)
		return nil, err
	}

	return s.groupRepo.GroupShow(ctx, groupObjectID)
}

func (s *GroupService) GroupIndexUpdatedAt(ctx context.Context, appID string) (time.Time, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return time.Time{}, err
	}
	groups, err := s.groupRepo.GroupIndex(ctx, bson.M{"app_id": appObjectID})
	if err != nil {
		return time.Time{}, err
	}
	var updatedAt time.Time
	for _, group := range groups {
		if updatedAt.IsZero() || group.UpdatedAt.After(updatedAt) {
			updatedAt = group.UpdatedAt
		}
	}
	return updatedAt, nil
}
func (s *GroupService) GroupShowUpdatedAt(ctx context.Context, groupID string) (time.Time, error) {
	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return time.Time{}, err
	}
	group, err := s.groupRepo.GroupShow(ctx, groupObjectID)
	if err != nil {
		return time.Time{}, err
	}
	return group.UpdatedAt, nil
}
