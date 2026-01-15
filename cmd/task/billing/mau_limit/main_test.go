package main

import (
	"context"
	"testing"
	"time"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	repository_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mock"
	service_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/service/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func TestCheckUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockControl := service_mock.NewMockUsageControl(ctrl)
	mockUsers := repository_mock.NewMockUsers(ctrl)

	ctx := context.Background()
	userID := primitive.NewObjectID()
	report := model.AnalyticsReportItem{
		Value: userID.Hex(),
		Total: 1500,
	}

	mockControl.EXPECT().GetUserMauLimit(ctx, userID).Return(uint64(2000), nil)
	mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
		ID:                   userID,
		MauUsage:             0,
		MauNotificationStage: model.UserMauNotificationStageNone,
		MauNotificationDate:  time.Now().AddDate(0, 0, -4),
	}, nil)
	mockUsers.EXPECT().UpdateUser(ctx, gomock.Any(), gomock.Any()).Return(nil)

	checkUser(ctx, report, mockControl, mockUsers)
}

func TestCheckUserWithUnlimitedLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockControl := service_mock.NewMockUsageControl(ctrl)
	mockUsers := repository_mock.NewMockUsers(ctrl)

	ctx := context.Background()
	userID := primitive.NewObjectID()
	report := model.AnalyticsReportItem{
		Value: userID.Hex(),
		Total: 3000,
	}

	mockControl.EXPECT().GetUserMauLimit(ctx, userID).Return(uint64(0), nil)
	mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
		ID:                   userID,
		MauUsage:             0,
		MauNotificationStage: model.UserMauNotificationStageNone,
		MauNotificationDate:  time.Now().AddDate(0, 0, -4),
	}, nil)
	mockUsers.EXPECT().UpdateUser(ctx, gomock.Any(), gomock.Any()).Return(nil)

	checkUser(ctx, report, mockControl, mockUsers)
}

func TestCheckUserWithWarning(t *testing.T) {
	test := []struct {
		name  string
		stage model.UserMauNotificationStage
		date  time.Time
	}{
		{
			name:  "Warning first time",
			stage: model.UserMauNotificationStageNone,
			date:  time.Now().AddDate(0, 0, 0),
		},
		{
			name:  "Warning after month",
			stage: model.UserMauNotificationStageWarning,
			date:  time.Now().AddDate(0, 0, -60),
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockControl := service_mock.NewMockUsageControl(ctrl)
			mockUsers := repository_mock.NewMockUsers(ctrl)

			ctx := context.Background()
			userID := primitive.NewObjectID()
			report := model.AnalyticsReportItem{
				Value: userID.Hex(),
				Total: 1900,
			}

			mockControl.EXPECT().GetUserMauLimit(ctx, userID).Return(uint64(2000), nil)
			mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
				ID:                   userID,
				MauUsage:             0,
				MauNotificationStage: model.UserMauNotificationStageWarning,
				MauNotificationDate:  time.Now().AddDate(0, 0, -60),
			}, nil)
			mockUsers.EXPECT().UpdateUser(ctx, gomock.Any(), gomock.Any()).Return(nil)
			mockControl.EXPECT().SendMauWarning(ctx, userID, uint64(1900), uint64(2000)).Return(nil)

			checkUser(ctx, report, mockControl, mockUsers)
		})
	}
}

func TestCheckUserWithAlert(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockControl := service_mock.NewMockUsageControl(ctrl)
	mockUsers := repository_mock.NewMockUsers(ctrl)

	ctx := context.Background()
	userID := primitive.NewObjectID()
	report := model.AnalyticsReportItem{
		Value: userID.Hex(),
		Total: 2001,
	}

	mockControl.EXPECT().GetUserMauLimit(ctx, userID).Return(uint64(2000), nil)
	mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
		ID:                   userID,
		MauUsage:             0,
		MauNotificationStage: model.UserMauNotificationStageNone,
		MauNotificationDate:  time.Now().AddDate(0, 0, -4),
	}, nil)
	mockUsers.EXPECT().UpdateUser(ctx, gomock.Any(), gomock.Any()).Return(nil)
	mockControl.EXPECT().SendMauAlert(ctx, userID, uint64(2001), uint64(2000)).Return(nil)

	checkUser(ctx, report, mockControl, mockUsers)
}

func TestCheckUserWithLimitReached(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockControl := service_mock.NewMockUsageControl(ctrl)
	mockUsers := repository_mock.NewMockUsers(ctrl)

	ctx := context.Background()
	userID := primitive.NewObjectID()
	report := model.AnalyticsReportItem{
		Value: userID.Hex(),
		Total: 2500,
	}

	mockControl.EXPECT().GetUserMauLimit(ctx, userID).Return(uint64(2000), nil)
	mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
		ID:                   userID,
		MauUsage:             0,
		MauNotificationStage: model.UserMauNotificationStageAlert,
		MauNotificationDate:  time.Now().AddDate(0, 0, -4),
	}, nil)
	mockUsers.EXPECT().UpdateUser(ctx, gomock.Any(), gomock.Any()).Return(nil)
	mockControl.EXPECT().DeactivateStories(ctx, userID).Return(int64(1), nil)
	mockControl.EXPECT().NotifyBlockedUser(ctx, userID).Return(nil)

	checkUser(ctx, report, mockControl, mockUsers)
}

func TestCheckUserWithLimitReachedAndAlertTimeout(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockControl := service_mock.NewMockUsageControl(ctrl)
	mockUsers := repository_mock.NewMockUsers(ctrl)

	ctx := context.Background()
	userID := primitive.NewObjectID()
	report := model.AnalyticsReportItem{
		Value: userID.Hex(),
		Total: 2500,
	}

	mockControl.EXPECT().GetUserMauLimit(ctx, userID).Return(uint64(2000), nil)
	mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
		ID:                   userID,
		MauUsage:             0,
		MauNotificationStage: model.UserMauNotificationStageAlert,
		MauNotificationDate:  time.Now().AddDate(0, 0, -2),
	}, nil)
	mockUsers.EXPECT().UpdateUser(ctx, gomock.Any(), gomock.Any()).Return(nil)

	checkUser(ctx, report, mockControl, mockUsers)
}
