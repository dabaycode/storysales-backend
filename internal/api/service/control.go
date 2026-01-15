package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v81"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/onesignal"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UsageControlService struct {
	freeLimit        uint64
	domain           string
	stats            repository.ReactionsStatistic
	users            repository.Users
	groups           repository.Groups
	stories          repository.Stories
	notifications    *onesignal.Client
	unlimitedPriceID string
}

func NewUsageControlService(
	config *config.Config,
	stats repository.ReactionsStatistic,
	users repository.Users,
	groups repository.Groups,
	stories repository.Stories,
) *UsageControlService {
	return &UsageControlService{
		freeLimit:        uint64(config.StripeConfig.DefaultLimit),
		domain:           config.HTTPConfig.Domain,
		stats:            stats,
		users:            users,
		groups:           groups,
		stories:          stories,
		notifications:    onesignal.NewClient(config.OneSignalConfig),
		unlimitedPriceID: config.StripeConfig.UnlimitedMauPriceID,
	}
}

func (s *UsageControlService) GetUserMauLimit(ctx context.Context, userID primitive.ObjectID) (uint64, error) {
	user, err := s.users.UserFindByID(ctx, userID)
	if err != nil {
		return 0, err
	}
	hasAccount := user.CustomerID != ""
	isNotExpired := user.SubscriptionFinish != nil && *user.SubscriptionFinish > time.Now().Unix()
	isActive := user.SubscriptionStatus == string(stripe.SubscriptionStatusActive)
	if hasAccount && isNotExpired && isActive {
		if user.PriceID == s.unlimitedPriceID {
			return 0, nil
		} else {
			return max(s.freeLimit, uint64(user.MauLimit)), nil
		}
	} else {
		return s.freeLimit, nil
	}
}

func (s *UsageControlService) GetUserMau(ctx context.Context, userID primitive.ObjectID) (uint64, error) {
	startOfMonth := time.Now().AddDate(0, 0, -time.Now().Day()+1).Truncate(24 * time.Hour)
	return s.stats.MonthlyActiveUsers(ctx, userID.Hex(), startOfMonth, time.Now())
}

func (s *UsageControlService) GetPremiumStatus(ctx context.Context, userID primitive.ObjectID) (bool, error) {
	user, err := s.users.UserFindByID(ctx, userID)
	if err != nil {
		return false, err
	}
	hasAccount := user.CustomerID != ""
	isNotExpired := user.SubscriptionFinish != nil && *user.SubscriptionFinish > time.Now().Unix()
	isActive := user.SubscriptionStatus == string(stripe.SubscriptionStatusActive)
	return hasAccount && isNotExpired && isActive, nil
}

func (s *UsageControlService) DeactivateStories(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	groups, err := s.groups.GroupIndex(ctx, bson.M{"user_id": userID})
	if err != nil {
		return 0, err
	}
	if len(groups) == 0 {
		logrus.Infof("No groups found for user: %s", userID.Hex())
		return 0, nil
	}
	groupIDs := make([]primitive.ObjectID, len(groups))
	for i, g := range groups {
		groupIDs[i] = g.ID
	}

	return s.stories.DeactivateStories(ctx, groupIDs)
}

func (s *UsageControlService) ActivateStories(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	groups, err := s.groups.GroupIndex(ctx, bson.M{"user_id": userID})
	if err != nil {
		return 0, err
	}
	if len(groups) == 0 {
		logrus.Infof("No groups found for user: %s", userID.Hex())
		return 0, nil
	}
	groupIDs := make([]primitive.ObjectID, len(groups))
	for i, g := range groups {
		groupIDs[i] = g.ID
	}

	return s.stories.ActivateStories(ctx, groupIDs)
}

func (s *UsageControlService) NotifyBlockedUser(ctx context.Context, userID primitive.ObjectID) error {
	user, err := s.users.UserFindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Email == "" {
		return fmt.Errorf("User %s has no email", userID.Hex())
	}
	event := onesignal.Notification{
		"template_id":          onesignal.TemplateStoriesDeactivated,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"year":   time.Now().Year(),
			"domain": s.domain,
		},
	}
	return s.notifications.SendNotification(ctx, event)
}

func (s *UsageControlService) NotifyUnblockedUser(ctx context.Context, userID primitive.ObjectID) error {
	user, err := s.users.UserFindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Email == "" {
		return fmt.Errorf("User %s has no email", userID.Hex())
	}
	event := onesignal.Notification{
		"template_id":          onesignal.TemplateStoriesActivated,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"year":   time.Now().Year(),
			"domain": s.domain,
		},
	}
	err = s.notifications.SendNotification(ctx, event)
	if err != nil {
		return err
	}
	return s.users.UpdateMauNotificationStage(ctx, userID, model.UserMauNotificationStageNone)
}

func (s *UsageControlService) SendMauAlert(
	ctx context.Context,
	userID primitive.ObjectID,
	mauUsage uint64,
	mauLimit uint64,
) error {
	user, err := s.users.UserFindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Email == "" {
		return fmt.Errorf("User %s has no email", userID.Hex())
	}
	event := onesignal.Notification{
		"template_id":          onesignal.TemplateMauAlert,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"year":      time.Now().Year(),
			"domain":    s.domain,
			"mau_usage": mauUsage,
			"mau_limit": mauLimit,
		},
	}
	err = s.notifications.SendNotification(ctx, event)
	if err != nil {
		return err
	}
	return s.users.UpdateMauNotificationStage(ctx, userID, model.UserMauNotificationStageAlert)
}

func (s *UsageControlService) SendMauWarning(
	ctx context.Context,
	userID primitive.ObjectID,
	mauUsage uint64,
	mauLimit uint64,
) error {
	user, err := s.users.UserFindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Email == "" {
		return fmt.Errorf("User %s has no email", userID.Hex())
	}
	event := onesignal.Notification{
		"template_id":          onesignal.TemplateMauWarning,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"year":      time.Now().Year(),
			"domain":    s.domain,
			"mau_usage": mauUsage,
			"mau_limit": mauLimit,
		},
	}
	err = s.notifications.SendNotification(ctx, event)
	if err != nil {
		return err
	}
	return s.users.UpdateMauNotificationStage(ctx, userID, model.UserMauNotificationStageWarning)
}
