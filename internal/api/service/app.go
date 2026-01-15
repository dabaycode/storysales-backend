package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AppService struct {
	appRepo           repository.Apps
	groupRepo         repository.Groups
	storyRepo         repository.Stories
	collaborationRepo repository.Collaborations
	userRepo          repository.Users
	ablt              *ability.Ability
	stripeService     Stripe
}

func NewAppService(
	appRepo repository.Apps,
	groupRepo repository.Groups,
	storyRepo repository.Stories,
	collaborationRepo repository.Collaborations,
	userRepo repository.Users,
	ablt *ability.Ability,
	stripeService Stripe) *AppService {
	return &AppService{
		appRepo:           appRepo,
		groupRepo:         groupRepo,
		storyRepo:         storyRepo,
		collaborationRepo: collaborationRepo,
		userRepo:          userRepo,
		ablt:              ablt,
		stripeService:     stripeService,
	}
}

func (s *AppService) AppCreate(ctx context.Context, input model.AppInputCreate, userID primitive.ObjectID) (*model.App, error) {
	input.SdkToken = uuid.New().String()
	input.UserID = userID
	input.CreatedAt = time.Now()
	input.UpdatedAt = input.CreatedAt

	appID, err := s.appRepo.AppCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	collaboratorTime := time.Now()
	inputCollaborator := &model.CollaborationInputCreate{
		CreatorID:         user.ID,
		CollaboratorID:    user.ID,
		CollaboratorEmail: user.Email,
		AppID:             appID,
		Role:              model.CollaborationRoleOwner,
		Status:            model.CollaborationStatusConfirm,
		CreatedAt:         collaboratorTime,
		UpdatedAt:         collaboratorTime,
	}
	_, err = s.collaborationRepo.CollaborationCreate(ctx, inputCollaborator)
	if err != nil {
		return nil, err
	}

	app, err := s.appRepo.AppFindByID(ctx, appID)
	if err != nil {
		return nil, err
	}

	return &app, nil
}

func (s *AppService) AppFindByID(ctx context.Context, id string) (model.App, error) {
	appObjectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		logrus.Error(err)
		return model.App{}, errors.New("app id is of invalid type")
	}

	return s.appRepo.AppFindByID(ctx, appObjectID)
}

func (s *AppService) AppShowWithUserData(ctx context.Context, id string, userID primitive.ObjectID) (*model.AppShowWithUserData, error) {
	appObjectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		logrus.Error(err)
		return nil, errors.New("app id is of invalid type")
	}

	app, err := s.appRepo.AppFindByID(ctx, appObjectID)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	user, err := s.userRepo.UserFindByID(ctx, app.UserID)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	var collaborationRole model.CollaborationRole

	if user.ID == userID {
		collaborationRole = model.CollaborationRoleOwner
	} else {
		filter := bson.M{"collaborator_id": userID, "app_id": app.ID, "status": model.CollaborationStatusConfirm}
		collaborations, err := s.collaborationRepo.CollaborationWhere(ctx, &filter)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}

		if len(collaborations) != 1 {
			err = fmt.Errorf("error collaboration not found: %s", userID)
			logrus.Error(err)
			return nil, err
		}

		collaboration := collaborations[0]
		collaborationRole = collaboration.Role
	}

	appWithUserData := &model.AppShowWithUserData{
		ID:                 app.ID,
		UserID:             app.UserID,
		CollaborationRole:  collaborationRole,
		Title:              app.Title,
		Domain:             app.Domain,
		IosAppID:           app.IosAppID,
		AndroidAppID:       app.AndroidAppID,
		Share:              app.Share,
		SdkToken:           app.SdkToken,
		SettingIos:         app.SettingIos,
		SettingAndroid:     app.SettingAndroid,
		Settings:           app.Settings,
		Localization:       app.Localization,
		StoriesCount:       s.storiesCount(ctx, appObjectID),
		CollaboratorsCount: s.collaboratorsCount(ctx, appObjectID),
		CreatedAt:          app.CreatedAt,
		UpdatedAt:          app.UpdatedAt,
	}

	return appWithUserData, nil
}

func (s *AppService) AppFindByTokenSDK(ctx context.Context, tokenSDK string) (model.App, error) {
	return s.appRepo.AppFindByTokenSDK(ctx, tokenSDK)
}

func (s *AppService) AppByTokenSDKUpdatedAt(ctx context.Context, tokenSDK string) (time.Time, error) {
	app, err := s.appRepo.AppFindByTokenSDK(ctx, tokenSDK)
	if err != nil {
		logrus.Error(err)
		return time.Time{}, err
	}
	return app.UpdatedAt, nil
}

func (s *AppService) AppIndex(ctx context.Context, userID primitive.ObjectID) ([]model.App, error) {
	collaborations, err := s.collaborationRepo.CollaborationWhere(ctx, &bson.M{"collaborator_id": userID, "status": model.CollaborationStatusConfirm})
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	appIDs := make([]primitive.ObjectID, 0)
	for _, collaboration := range collaborations {
		appIDs = append(appIDs, collaboration.AppID)
	}

	filter := bson.M{
		"$or": []bson.M{
			{"_id": bson.M{"$in": appIDs}},
			{"user_id": userID},
		},
	}
	apps, err := s.appRepo.AppWhere(ctx, &filter)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	return apps, nil
}

func (s *AppService) AppUpdate(ctx context.Context, input model.AppInputUpdate, appID string, userID primitive.ObjectID) error {
	appObjectID, err := primitive.ObjectIDFromHex(appID)
	if err != nil {
		logrus.Error(err)
		return errors.New("app id is of invalid type")
	}

	input.UpdatedAt = time.Now()

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return err
	}

	app, err := s.appRepo.AppFindByID(ctx, appObjectID)
	if err != nil {
		return err
	}

	defaultLang := input.Localization.Default
	if len(defaultLang) == 0 {
		defaultLang = app.Localization.Default
		input.Localization.Default = defaultLang
	}

	langMap := make(map[string]string)
	for _, appLang := range app.Localization.Languages {
		langMap[appLang] = appLang
	}

	groups, err := s.groupRepo.GroupIndex(ctx, bson.M{"app_id": appObjectID})
	if err != nil {
		logrus.Error(err)
	}

	for _, lang := range input.Localization.Languages {
		if _, ok := langMap[lang]; ok {
			continue
		}

		for _, group := range groups {
			group.Title[lang] = group.Title[defaultLang]
			group.ImageURL[lang] = group.ImageURL[defaultLang]

			gInp := model.GroupInputUpdate{
				Title:    group.Title,
				ImageURL: group.ImageURL,
				Type:     &group.Type,
				Settings: group.Settings,
			}

			err = s.groupRepo.GroupUpdate(ctx, group.ID, &gInp)
			if err != nil {
				logrus.Error(err)
				continue
			}

			stories, err := s.storyRepo.StoryIndex(ctx, group.ID)
			if err != nil {
				logrus.Error(err)
				continue
			}

			for _, story := range stories {
				storyDataMap, err := s.storyRepo.StoryDataIndex(ctx, story.ID)
				if err != nil {
					logrus.Error(err)
					continue
				}

				storyData := storyDataMap[defaultLang]
				storyData.ID = primitive.NewObjectID()
				storyData.IsSyncDesignActive = true
				storyData.Status = model.StoryStatusDraft
				storyData.Locale = lang
				storyData.Widgets = make([]json.RawMessage, len(storyDataMap[defaultLang].Widgets))
				copy(storyData.Widgets, storyDataMap[defaultLang].Widgets)

				for i, w := range storyData.Widgets {
					var data map[string]interface{}

					if err = json.Unmarshal(w, &data); err != nil {
						logrus.Error(err)
						continue
					}

					payload, err := json.Marshal(data)
					if err != nil {
						logrus.Error(err)
						continue
					}

					storyData.Widgets[i] = payload
				}

				err = s.storyRepo.StoryDataUpdateWithLanguage(ctx, story.ID, storyData, lang)
				if err != nil {
					logrus.Error(err)
					continue
				}
			}
		}
	}

	return s.appRepo.AppUpdate(ctx, input, appObjectID)
}

func (s *AppService) AppDelete(ctx context.Context, id string, userID primitive.ObjectID) error {
	appObjectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		logrus.Error(err)
		return errors.New("app id is of invalid type")
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return err
	}

	return s.appRepo.AppDelete(ctx, appObjectID)
}

func (s *AppService) storiesCount(ctx context.Context, appObjectID primitive.ObjectID) model.StoryCount {
	result, err := s.appRepo.StoriesCountByApp(ctx, appObjectID)
	if err != nil {
		logrus.Error(err)
		return result
	}

	return result
}

func (s *AppService) collaboratorsCount(ctx context.Context, appObjectID primitive.ObjectID) int {
	filter := bson.M{"app_id": appObjectID}
	collaboratorsCount, err := s.collaborationRepo.CollaboratorsCount(ctx, &filter)
	if err != nil {
		return 0
	}

	return int(collaboratorsCount)
}

func (s *AppService) AppStoriesCount(ctx context.Context, userID primitive.ObjectID) ([]model.AppStoriesCountResponse, error) {
	return s.appRepo.StoriesCountByUser(ctx, userID)
}
