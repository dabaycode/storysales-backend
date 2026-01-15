package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StoryService struct {
	storyRepo              repository.Stories
	reactionsStatisticRepo repository.ReactionsStatistic
	ablt                   *ability.Ability
}

func NewStoryService(storyRepo repository.Stories, reactionsStatisticRepo repository.ReactionsStatistic, ablt *ability.Ability) *StoryService {
	return &StoryService{
		storyRepo:              storyRepo,
		reactionsStatisticRepo: reactionsStatisticRepo,
		ablt:                   ablt,
	}
}

func (s *StoryService) StoryIndex(ctx context.Context, appID, groupID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) ([]model.StoryAPIResponse, error) {
	if !sdkAuth {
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
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return nil, err
	}

	stories, err := s.storyRepo.StoryIndex(ctx, groupObjectID)
	if err != nil {
		return nil, err
	}

	var storyIDs []string
	for _, story := range stories {
		storyIDs = append(storyIDs, story.ID.Hex())
	}

	if statistic == "true" {
		stats, err := s.reactionsStatisticRepo.StoriesStatistic(ctx, storyIDs, dateFrom, dateTo)
		if err != nil {
			return nil, err
		}

		result := make(map[string]*model.StoryStatistic)
		for _, stat := range stats {
			res := &model.StoryStatistic{
				Actions:  uint(stat.Action),
				Views:    uint(stat.Open),
				Next:     uint(stat.Next),
				Back:     uint(stat.Back),
				Close:    uint(stat.Close),
				Duration: stat.Duration,
			}
			if res.Views != 0 {
				res.Duration = res.Duration / float64(res.Views)
			}
			result[stat.StoryID] = res
		}

		for i, g := range stories {
			stories[i].Statistic = result[g.ID.Hex()]

			if stories[i].Statistic == nil {
				stories[i].Statistic = &model.StoryStatistic{}
			}
		}
	}

	return stories, nil
}

func (s *StoryService) StoryIndexUpdatedAt(ctx context.Context, appID, groupID string, userID primitive.ObjectID, sdkAuth bool) (time.Time, error) {
	if !sdkAuth {
		appObjectID, err := primitive.ObjectIDFromHex(appID)
		if err != nil {
			err = fmt.Errorf("app id is of invalid type %s", appID)
			logrus.Error(err)
			return time.Time{}, err
		}

		if err = s.ablt.App.CheckReadAbility(ctx, appObjectID, userID); err != nil {
			logrus.Error(err)
			return time.Time{}, err
		}
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return time.Time{}, err
	}

	stories, err := s.storyRepo.StoryIndex(ctx, groupObjectID)
	if err != nil {
		return time.Time{}, err
	}
	var updatedAt time.Time
	for _, story := range stories {
		if !story.UpdatedAt.IsZero() && story.UpdatedAt.After(updatedAt) {
			updatedAt = story.UpdatedAt
		}
	}
	return updatedAt, nil
}

func (s *StoryService) StoryCreate(ctx context.Context, appID, groupID string, userID primitive.ObjectID, input *model.StoryInputCreate) (*model.StoryAPIResponse, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return nil, err
	}

	if err = s.ablt.App.CheckUserAdminOrMember(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return nil, err
	}

	currentTime := time.Now()
	input.ID = primitive.NewObjectID()
	input.CreatorID = userID
	input.GroupID = groupObjectID
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	storyID, err := s.storyRepo.StoryCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	return s.storyRepo.StoryShow(ctx, storyID)
}

func (s *StoryService) StoryUpdate(ctx context.Context, appID, groupID, storyID string, userID primitive.ObjectID, input *model.StoryInputUpdate) (*model.StoryAPIResponse, error) {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	_, err = primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return nil, err
	}

	if err = s.ablt.App.CheckUserAdminOrMember(ctx, appObjectID, userID); err != nil {
		return nil, err
	}

	storyObjectID, err := primitive.ObjectIDFromHex(storyID)
	if err != nil {
		err = fmt.Errorf("story id is of invalid type %s", storyID)
		logrus.Error(err)
		return nil, err
	}

	input.UpdatedAt = time.Now()

	if err = s.storyRepo.StoryUpdate(ctx, storyObjectID, input); err != nil {
		return nil, err
	}

	return s.storyRepo.StoryShow(ctx, storyObjectID)
}

func (s *StoryService) StoryShow(ctx context.Context, appID, groupID, storyID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) (*model.StoryAPIResponse, error) {
	if !sdkAuth {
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
	}

	_, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return nil, err
	}

	storyObjectID, err := primitive.ObjectIDFromHex(storyID)
	if err != nil {
		err = fmt.Errorf("story id is of invalid type %s", appID)
		logrus.Error(err)
		return nil, err
	}

	story, err := s.storyRepo.StoryShow(ctx, storyObjectID)
	if err != nil {
		return nil, err
	}

	if statistic == "true" {
		stats, err := s.reactionsStatisticRepo.StoriesStatistic(ctx, []string{storyID}, dateFrom, dateTo)
		if err != nil {
			return nil, err
		}
		if len(stats) > 0 {
			story.Statistic = &model.StoryStatistic{
				Actions:  uint(stats[0].Action),
				Views:    uint(stats[0].Open),
				Next:     uint(stats[0].Next),
				Back:     uint(stats[0].Back),
				Close:    uint(stats[0].Close),
				Duration: stats[0].Duration,
			}
		} else {
			story.Statistic = &model.StoryStatistic{}
		}
		if story.Statistic.Views != 0 {
			story.Statistic.Duration = story.Statistic.Duration / float64(story.Statistic.Views)
		}
	}

	return story, err
}

func (s *StoryService) StoryDelete(ctx context.Context, appID, groupID, storyID string, userID primitive.ObjectID) error {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return err
	}

	_, err = primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return err
	}

	storyObjectID, err := primitive.ObjectIDFromHex(storyID)
	if err != nil {
		err = fmt.Errorf("story id is of invalid type %s", appID)
		logrus.Error(err)
		return err
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return err
	}

	return s.storyRepo.StoryDelete(ctx, storyObjectID)
}

func (s *StoryService) StoryToSDK(story *model.StoryAPIResponse, locale string) model.StorySDKResponse {
	return model.StorySDKResponse{
		ID:        story.ID,
		CreatorID: story.CreatorID,
		GroupID:   story.GroupID,
		Position:  story.Position,
		StoryData: story.StoryData[locale],
		LayerData: story.LayerData,
		CreatedAt: story.CreatedAt,
		UpdatedAt: story.UpdatedAt,
	}
}

func (s *StoryService) GroupTemplateStoryIndex(ctx context.Context, groupTemplateID string) ([]model.StoryAPIResponse, error) {
	groupObjectID, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupTemplateID)
		logrus.Error(err)
		return nil, err
	}

	return s.storyRepo.StoryIndex(ctx, groupObjectID)
}

func (s *StoryService) GroupTemplateStoryCreate(ctx context.Context, groupTemplateID string, userID primitive.ObjectID, input *model.StoryInputCreate) (*model.StoryAPIResponse, error) {
	groupObjectID, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupTemplateID)
		logrus.Error(err)
		return nil, err
	}

	currentTime := time.Now()
	input.ID = primitive.NewObjectID()
	input.CreatorID = userID
	input.GroupID = groupObjectID
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	storyID, err := s.storyRepo.StoryCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	return s.storyRepo.StoryShow(ctx, storyID)
}

func (s *StoryService) GroupTemplateStoryShow(ctx context.Context, groupTemplateID, groupTemplateStoryID string) (*model.StoryAPIResponse, error) {
	_, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupTemplateID)
		logrus.Error(err)
		return nil, err
	}

	storyObjectID, err := primitive.ObjectIDFromHex(groupTemplateStoryID)
	if err != nil {
		err = fmt.Errorf("story id is of invalid type %s", groupTemplateStoryID)
		logrus.Error(err)
		return nil, err
	}

	return s.storyRepo.StoryShow(ctx, storyObjectID)
}

func (s *StoryService) GroupTemplateStoryUpdate(ctx context.Context, groupTemplateID, groupTemplateStoryID string, input *model.StoryInputUpdate) (*model.StoryAPIResponse, error) {
	_, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupTemplateID)
		logrus.Error(err)
		return nil, err
	}

	storyObjectID, err := primitive.ObjectIDFromHex(groupTemplateStoryID)
	if err != nil {
		err = fmt.Errorf("story id is of invalid type %s", groupTemplateStoryID)
		logrus.Error(err)
		return nil, err
	}

	input.UpdatedAt = time.Now()

	if err = s.storyRepo.StoryUpdate(ctx, storyObjectID, input); err != nil {
		return nil, err
	}

	return s.storyRepo.StoryShow(ctx, storyObjectID)
}

func (s *StoryService) GroupTemplateStoryDelete(ctx context.Context, groupTemplateID, groupTemplateStoryID string) error {
	_, err := primitive.ObjectIDFromHex(groupTemplateID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupTemplateID)
		logrus.Error(err)
		return err
	}

	storyObjectID, err := primitive.ObjectIDFromHex(groupTemplateStoryID)
	if err != nil {
		err = fmt.Errorf("story id is of invalid type %s", groupTemplateStoryID)
		logrus.Error(err)
		return err
	}

	return s.storyRepo.StoryDelete(ctx, storyObjectID)
}

func (s *StoryService) StoryUpdateStatuses(ctx context.Context, appID, groupID string, userID primitive.ObjectID, input *model.StoryUpdateStatusesRequest) error {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		err = fmt.Errorf("app id is of invalid type %s", appID)
		logrus.Error(err)
		return err
	}

	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return err
	}

	if err = s.ablt.App.CheckUserAdminOrMember(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return err
	}

	if input.Status == model.StoryStatusActive {
		return s.storyRepo.UpdateStatusesToActiveByLocale(ctx, groupObjectID, input.Locale)
	} else {
		return s.storyRepo.UpdateStatusesByLocale(ctx, groupObjectID, string(input.Status), input.Locale)
	}
}

func (s *StoryService) GroupTemplateStoryUpdateStatuses(ctx context.Context, groupID string, input *model.StoryUpdateStatusesRequest) error {
	groupObjectID, err := primitive.ObjectIDFromHex(groupID)
	if err != nil {
		err = fmt.Errorf("group id is of invalid type %s", groupID)
		logrus.Error(err)
		return err
	}

	if input.Status == model.StoryStatusActive {
		return s.storyRepo.UpdateStatusesToActiveByLocale(ctx, groupObjectID, input.Locale)
	} else {
		return s.storyRepo.UpdateStatusesByLocale(ctx, groupObjectID, string(input.Status), input.Locale)
	}
}
