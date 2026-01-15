package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	repository_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mock"
	service_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/service/mock"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	ability_mock "gitlab.com/softeamapps/storysdk-backend/pkg/ability/mock"
)

func TestAppService_AppUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAppRepo := repository_mock.NewMockApps(ctrl)
	mockGroupRepo := repository_mock.NewMockGroups(ctrl)
	mockStoryRepo := repository_mock.NewMockStories(ctrl)
	mockCollaborationRepo := repository_mock.NewMockCollaborations(ctrl)
	mockUserRepo := repository_mock.NewMockUsers(ctrl)
	mockAbilityRepo := ability_mock.NewMockRepo(ctrl)
	mockAbility := &ability.Ability{
		App:           mockAbilityRepo,
		Collaboration: mockAbilityRepo,
	}
	mockStripeService := service_mock.NewMockStripe(ctrl)

	appService := NewAppService(mockAppRepo, mockGroupRepo, mockStoryRepo, mockCollaborationRepo, mockUserRepo, mockAbility, mockStripeService)

	ctx := context.Background()
	appID := primitive.NewObjectID().Hex()
	userID := primitive.NewObjectID()

	input := model.AppInputUpdate{
		Localization: model.AppLocalization{
			Default:   "en",
			Languages: []string{"en", "fr"},
		},
	}

	appObjectID, _ := primitive.ObjectIDFromHex(appID)
	app := model.App{
		ID: appObjectID,
		Localization: model.AppLocalization{
			Default:   "en",
			Languages: []string{"en"},
		},
	}

	mockAbilityRepo.EXPECT().CheckUserAdmin(ctx, appObjectID, userID).Return(nil)
	mockAppRepo.EXPECT().AppFindByID(ctx, appObjectID).Return(app, nil)
	mockGroupRepo.EXPECT().GroupIndex(ctx, bson.M{"app_id": appObjectID}).Return([]model.Group{}, nil)
	mockAppRepo.EXPECT().AppUpdate(ctx, gomock.Any(), appObjectID).DoAndReturn(
		func(ctx context.Context, updatedInput model.AppInputUpdate, id primitive.ObjectID) error {
			assert.Equal(t, input.Localization, updatedInput.Localization)
			assert.NotEqual(t, primitive.DateTime(0), updatedInput.UpdatedAt) // Check if UpdatedAt is not the default time
			return nil
		})

	err := appService.AppUpdate(ctx, input, appID, userID)
	assert.NoError(t, err)
}

func TestAppService_AppUpdate_DefaultLangEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAppRepo := repository_mock.NewMockApps(ctrl)
	mockGroupRepo := repository_mock.NewMockGroups(ctrl)
	mockStoryRepo := repository_mock.NewMockStories(ctrl)
	mockCollaborationRepo := repository_mock.NewMockCollaborations(ctrl)
	mockUserRepo := repository_mock.NewMockUsers(ctrl)
	mockAbilityRepo := ability_mock.NewMockRepo(ctrl)
	mockAbility := &ability.Ability{
		App:           mockAbilityRepo,
		Collaboration: mockAbilityRepo,
	}
	mockStripeService := service_mock.NewMockStripe(ctrl)

	appService := NewAppService(mockAppRepo, mockGroupRepo, mockStoryRepo, mockCollaborationRepo, mockUserRepo, mockAbility, mockStripeService)

	ctx := context.Background()
	appID := primitive.NewObjectID().Hex()
	userID := primitive.NewObjectID()

	input := model.AppInputUpdate{
		Localization: model.AppLocalization{
			Languages: []string{"en", "fr"},
		},
	}

	appObjectID, _ := primitive.ObjectIDFromHex(appID)
	app := model.App{
		ID: appObjectID,
		Localization: model.AppLocalization{
			Default:   "en",
			Languages: []string{"en"},
		},
	}

	mockAbilityRepo.EXPECT().CheckUserAdmin(ctx, appObjectID, userID).Return(nil)
	mockAppRepo.EXPECT().AppFindByID(ctx, appObjectID).Return(app, nil)
	mockGroupRepo.EXPECT().GroupIndex(ctx, bson.M{"app_id": appObjectID}).Return([]model.Group{}, nil)
	mockAppRepo.EXPECT().AppUpdate(ctx, gomock.Any(), appObjectID).DoAndReturn(
		func(ctx context.Context, updatedInput model.AppInputUpdate, id primitive.ObjectID) error {
			assert.Equal(t, input.Localization.Languages, updatedInput.Localization.Languages)
			assert.Equal(t, "en", updatedInput.Localization.Default)
			return nil
		})

	err := appService.AppUpdate(ctx, input, appID, userID)
	assert.NoError(t, err)
}

func TestAppService_AppUpdate_CopyDefaultLanguageStories(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAppRepo := repository_mock.NewMockApps(ctrl)
	mockGroupRepo := repository_mock.NewMockGroups(ctrl)
	mockStoryRepo := repository_mock.NewMockStories(ctrl)
	mockCollaborationRepo := repository_mock.NewMockCollaborations(ctrl)
	mockUserRepo := repository_mock.NewMockUsers(ctrl)
	mockAbilityRepo := ability_mock.NewMockRepo(ctrl)
	mockAbility := &ability.Ability{
		App:           mockAbilityRepo,
		Collaboration: mockAbilityRepo,
	}
	mockStripeService := service_mock.NewMockStripe(ctrl)

	appService := NewAppService(mockAppRepo, mockGroupRepo, mockStoryRepo, mockCollaborationRepo, mockUserRepo, mockAbility, mockStripeService)

	ctx := context.Background()
	appID := primitive.NewObjectID().Hex()
	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	storyID := primitive.NewObjectID()
	storyDataEnID := primitive.NewObjectID()

	input := model.AppInputUpdate{
		Localization: model.AppLocalization{
			Default:   "en",
			Languages: []string{"en", "fr"},
		},
	}

	appObjectID, _ := primitive.ObjectIDFromHex(appID)
	app := model.App{
		ID: appObjectID,
		Localization: model.AppLocalization{
			Default:   "en",
			Languages: []string{"en"},
		},
	}
	group := model.Group{
		ID: groupID,
		Title: map[string]string{
			"en": "title_en",
			"de": "title_de",
		},
		ImageURL: map[string]string{
			"en": "imageURL_en",
			"de": "imageURL_de",
		},
		Type: "type",
	}
	expectedInput := model.GroupInputUpdate{
		Title: map[string]string{
			"en": "title_en",
			"de": "title_de",
			"fr": "title_en",
		},
		ImageURL: map[string]string{
			"en": "imageURL_en",
			"de": "imageURL_de",
			"fr": "imageURL_en",
		},
		Type: &group.Type,
	}

	story := model.StoryAPIResponse{
		ID: storyID,
	}

	storyData := model.StoryData{
		ID:         storyDataEnID,
		Background: json.RawMessage(`{"type":"color","color":"#ffffff"}`),
		Status:     model.StoryStatusActive,
		Widgets: []json.RawMessage{
			json.RawMessage(`{"type":"text","text":"Hello World"}`),
		},
		Locale:  "en",
		StoryID: storyID,
	}

	mockAbilityRepo.EXPECT().CheckUserAdmin(ctx, appObjectID, userID).Return(nil)
	mockAppRepo.EXPECT().AppFindByID(ctx, appObjectID).Return(app, nil)
	mockGroupRepo.EXPECT().GroupIndex(ctx, bson.M{"app_id": appObjectID}).Return([]model.Group{group}, nil)
	mockGroupRepo.EXPECT().GroupUpdate(ctx, groupID, &expectedInput).Return(nil)
	mockStoryRepo.EXPECT().StoryIndex(ctx, groupID).Return([]model.StoryAPIResponse{story}, nil)
	mockStoryRepo.EXPECT().StoryDataIndex(ctx, storyID).Return(map[string]model.StoryData{
		"en": storyData,
	}, nil)
	mockStoryRepo.EXPECT().StoryDataUpdateWithLanguage(ctx, storyID, gomock.Any(), "fr").DoAndReturn(
		func(ctx context.Context, storyID primitive.ObjectID, data model.StoryData, locale string) error {
			var expectedBackground, actualBackground []map[string]interface{}
			json.Unmarshal(storyData.Background, &expectedBackground)
			json.Unmarshal(data.Background, &actualBackground)
			assert.ElementsMatch(t, expectedBackground, actualBackground)

			var expectedWidgets, actualWidgets []map[string]interface{}
			json.Unmarshal(storyData.Widgets[0], &expectedWidgets)
			json.Unmarshal(data.Widgets[0], &actualWidgets)
			assert.ElementsMatch(t, expectedWidgets, actualWidgets)

			assert.NotEqual(t, storyData.ID, data.ID)
			assert.Equal(t, model.StoryStatusDraft, data.Status)
			assert.Equal(t, "fr", data.Locale)
			assert.Equal(t, true, data.IsSyncDesignActive)
			return nil
		})
	mockAppRepo.EXPECT().AppUpdate(ctx, gomock.Any(), appObjectID).DoAndReturn(
		func(ctx context.Context, updatedInput model.AppInputUpdate, id primitive.ObjectID) error {
			assert.Equal(t, input.Localization.Languages, updatedInput.Localization.Languages)
			assert.Equal(t, "en", updatedInput.Localization.Default)
			return nil
		})

	err := appService.AppUpdate(ctx, input, appID, userID)
	assert.NoError(t, err)
}

func TestAppService_AppUpdate_InvalidAppID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAppRepo := repository_mock.NewMockApps(ctrl)
	mockGroupRepo := repository_mock.NewMockGroups(ctrl)
	mockStoryRepo := repository_mock.NewMockStories(ctrl)
	mockCollaborationRepo := repository_mock.NewMockCollaborations(ctrl)
	mockUserRepo := repository_mock.NewMockUsers(ctrl)
	mockAbility := ability_mock.NewMockAbility(ctrl)
	mockStripeService := service_mock.NewMockStripe(ctrl)

	appService := NewAppService(mockAppRepo, mockGroupRepo, mockStoryRepo, mockCollaborationRepo, mockUserRepo, mockAbility, mockStripeService)

	ctx := context.Background()
	appID := "invalidAppID"
	userID := primitive.NewObjectID()

	input := model.AppInputUpdate{}

	err := appService.AppUpdate(ctx, input, appID, userID)
	assert.Error(t, err)
	assert.Equal(t, "app id is of invalid type", err.Error())
}

func TestAppService_AppUpdate_CheckUserAdminError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAppRepo := repository_mock.NewMockApps(ctrl)
	mockGroupRepo := repository_mock.NewMockGroups(ctrl)
	mockStoryRepo := repository_mock.NewMockStories(ctrl)
	mockCollaborationRepo := repository_mock.NewMockCollaborations(ctrl)
	mockUserRepo := repository_mock.NewMockUsers(ctrl)
	mockAbilityRepo := ability_mock.NewMockRepo(ctrl)
	mockAbility := &ability.Ability{
		App:           mockAbilityRepo,
		Collaboration: mockAbilityRepo,
	}
	mockStripeService := service_mock.NewMockStripe(ctrl)

	appService := NewAppService(mockAppRepo, mockGroupRepo, mockStoryRepo, mockCollaborationRepo, mockUserRepo, mockAbility, mockStripeService)

	ctx := context.Background()
	appID := primitive.NewObjectID().Hex()
	userID := primitive.NewObjectID()

	input := model.AppInputUpdate{}

	appObjectID, _ := primitive.ObjectIDFromHex(appID)
	mockAbilityRepo.EXPECT().CheckUserAdmin(ctx, appObjectID, userID).Return(errors.New("user is not admin"))

	err := appService.AppUpdate(ctx, input, appID, userID)
	assert.Error(t, err)
	assert.Equal(t, "user is not admin", err.Error())
}
