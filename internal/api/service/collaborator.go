package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"gitlab.com/softeamapps/storysdk-backend/pkg/onesignal"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CollaborationService struct {
	collaborationRepo repository.Collaborations
	userRepo          repository.Users
	appRepo           repository.Apps
	ablt              *ability.Ability
	oneSignal         *onesignal.Client
	httpCfg           *config.HTTPConfig
}

func NewCollaborationService(collaborationRepo repository.Collaborations, userRepo repository.Users, appRepo repository.Apps, ablt *ability.Ability, oneSignal *onesignal.Client, httpCfg *config.HTTPConfig) *CollaborationService {
	return &CollaborationService{
		collaborationRepo: collaborationRepo,
		userRepo:          userRepo,
		appRepo:           appRepo,
		ablt:              ablt,
		oneSignal:         oneSignal,
		httpCfg:           httpCfg,
	}
}

func (s *CollaborationService) CollaborationIndex(ctx context.Context, appID string, userID primitive.ObjectID) ([]model.Collaboration, error) {
	appObjectID, err := stringToObjectID(appID, "app")
	if err != nil {
		return []model.Collaboration{}, err
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return []model.Collaboration{}, err
	}

	return s.collaborationRepo.CollaborationIndex(ctx, appObjectID)
}

func (s *CollaborationService) CollaborationCreate(ctx context.Context, appID string, userID primitive.ObjectID, input *model.CollaborationInputCreate) (*model.CollaboratorResponse, error) {
	appObjectID, err := stringToObjectID(appID, "app")
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	input.AppID = appObjectID
	input.Status = model.CollaborationStatusNew
	input.CreatorID = userID
	input.CollaboratorEmail = strings.ToLower(input.CollaboratorEmail)

	app, err := s.appRepo.AppFindByID(ctx, input.AppID)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.FindUserByEmail(ctx, input.CollaboratorEmail)
	if err == nil {
		input.CollaboratorID = user.ID
	}

	collaborationObjectID, err := s.collaborationRepo.CollaborationCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateNewCollaboration,
		"include_email_tokens": []string{input.CollaboratorEmail},
		"custom_data": onesignal.NotificationCustomData{
			"id":       collaborationObjectID,
			"app_id":   appObjectID,
			"year":     time.Now().Year(),
			"domain":   s.httpCfg.Domain,
			"app_name": app.Title,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		return nil, err
	}

	collaboration := &model.CollaboratorResponse{
		ID:                collaborationObjectID,
		CollaboratorID:    &input.CollaboratorID,
		CollaboratorEmail: input.CollaboratorEmail,
		Status:            input.Status,
		Role:              input.Role,
	}

	return collaboration, err
}

func (s *CollaborationService) CollaborationUpdate(ctx context.Context, appID, collaborationID string, userID primitive.ObjectID, input *model.CollaborationInputUpdate) (*model.CollaboratorResponse, error) {
	collaborationObjectID, err := stringToObjectID(collaborationID, "collaboration")
	if err != nil {
		return nil, err
	}

	appObjectID, err := stringToObjectID(appID, "app")
	if err != nil {
		return nil, err
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return nil, err
	}

	if err = s.collaborationRepo.CollaborationUpdate(ctx, appObjectID, collaborationObjectID, input); err != nil {
		logrus.Error(err)
		return nil, err
	}
	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return nil, err
	}

	collaborations, err := s.collaborationRepo.CollaborationWhere(ctx, &bson.M{"_id": collaborationObjectID})
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if len(collaborations) != 1 {
		err = fmt.Errorf("error collaboration not found: %s", collaborationObjectID)
		logrus.Error(err)
		return nil, err
	}

	collaboration := collaborations[0]

	collaborationResponse := &model.CollaboratorResponse{
		ID:                collaboration.ID,
		CollaboratorID:    &collaboration.CollaboratorID,
		CollaboratorEmail: collaboration.CollaboratorEmail,
		Role:              collaboration.Role,
		Status:            collaboration.Status,
	}
	return collaborationResponse, nil
}

func (s *CollaborationService) CollaborationDelete(ctx context.Context, appID, collaborationID string, userID primitive.ObjectID) error {
	collaborationObjectID, err := stringToObjectID(collaborationID, "collaboration")
	if err != nil {
		logrus.Error(err)
		return err
	}

	appObjectID, err := stringToObjectID(appID, "app")
	if err != nil {
		logrus.Error(err)
		return err
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		logrus.Error(err)
		return err
	}

	return s.collaborationRepo.CollaborationDelete(ctx, appObjectID, collaborationObjectID)
}

func (s *CollaborationService) CollaborationEmailUpdateStatus(ctx context.Context, appID, collaborationID string, status model.CollaborationStatus) error {
	collaborationObjectID, err := stringToObjectID(collaborationID, "collaboration")
	if err != nil {
		logrus.Error(err)
		return err
	}

	appObjectID, err := stringToObjectID(appID, "collaboration")
	if err != nil {
		logrus.Error(err)
		return err
	}

	_, err = s.collaborationRepo.CollaborationShow(ctx, appObjectID, collaborationObjectID, model.CollaborationStatusNew)
	if err != nil {
		logrus.Error(err)
		return err
	}

	input := model.CollaborationInputUpdate{
		Status: &status,
	}

	return s.collaborationRepo.CollaborationUpdate(ctx, appObjectID, collaborationObjectID, &input)
}

func (s *CollaborationService) CollaborationResend(ctx context.Context, appID, collaborationID string, userID primitive.ObjectID) error {
	collaborationObjectID, err := stringToObjectID(collaborationID, "collaboration")
	if err != nil {
		logrus.Error(err)
		return err
	}

	appObjectID, err := stringToObjectID(appID, "collaboration")
	if err != nil {
		logrus.Error(err)
		return err
	}

	if err = s.ablt.App.CheckUserAdmin(ctx, appObjectID, userID); err != nil {
		return err
	}

	app, err := s.appRepo.AppFindByID(ctx, appObjectID)
	if err != nil {
		return err
	}

	collaboration, err := s.collaborationRepo.CollaborationShow(ctx, appObjectID, collaborationObjectID, model.CollaborationStatusNew)
	if err != nil {
		logrus.Error(err)
		return err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateNewCollaboration,
		"include_email_tokens": []string{collaboration.CollaboratorEmail},
		"custom_data": onesignal.NotificationCustomData{
			"id":       collaborationObjectID,
			"app_id":   appObjectID,
			"year":     time.Now().Year(),
			"domain":   s.httpCfg.Domain,
			"app_name": app.Title,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}
