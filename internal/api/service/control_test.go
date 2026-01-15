package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stripe/stripe-go/v81"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	repository_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func TestGetUserMauLimit(t *testing.T) {
	tests := []struct {
		name               string
		mau                uint64
		customerID         string
		subscriptionFinish int64
		subscriptionStatus string
		priceID            string
		result             uint64
	}{
		{
			name:               "User has unlimited subscription",
			mau:                0,
			customerID:         "cus_PXkelB88JdDz3b",
			subscriptionFinish: time.Now().AddDate(0, 0, 1).Unix(),
			subscriptionStatus: string(stripe.SubscriptionStatusActive),
			priceID:            "unlimited",
			result:             0,
		},
		{
			name:               "User has active subscription",
			mau:                2000,
			customerID:         "cus_PXkelB88JdDz3b",
			subscriptionFinish: time.Now().AddDate(0, 0, 1).Unix(),
			subscriptionStatus: string(stripe.SubscriptionStatusActive),
			priceID:            "price_1J4J9v2eZvKYlo2C",
			result:             2000,
		},
		{
			name:               "User has expired subscription",
			mau:                2000,
			customerID:         "cus_PXkelB88JdDz3b",
			subscriptionFinish: time.Now().AddDate(0, 0, -1).Unix(),
			subscriptionStatus: string(stripe.SubscriptionStatusActive),
			priceID:            "price_1J4J9v2eZvKYlo2C",
			result:             1000,
		},
		{
			name:               "User has inactive subscription",
			mau:                2000,
			customerID:         "cus_PXkelB88JdDz3b",
			subscriptionFinish: time.Now().AddDate(0, 0, 1).Unix(),
			subscriptionStatus: string(stripe.SubscriptionStatusCanceled),
			priceID:            "price_1J4J9v2eZvKYlo2C",
			result:             1000,
		},
		{
			name:               "User has no subscription",
			mau:                2000,
			customerID:         "",
			subscriptionFinish: time.Now().AddDate(0, 0, 1).Unix(),
			subscriptionStatus: string(stripe.SubscriptionStatusActive),
			priceID:            "price_1J4J9v2eZvKYlo2C",
			result:             1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUsers := repository_mock.NewMockUsers(ctrl)
			mockReactionsStatistic := repository_mock.NewMockReactionsStatistic(ctrl)
			mockGroups := repository_mock.NewMockGroups(ctrl)
			mockStories := repository_mock.NewMockStories(ctrl)

			ctx := context.Background()
			userID := primitive.NewObjectID()

			cfg := config.NewDefaultConfig()
			cfg.StripeConfig.DefaultLimit = 1000
			cfg.StripeConfig.UnlimitedMauPriceID = "unlimited"

			service := NewUsageControlService(
				cfg,
				mockReactionsStatistic,
				mockUsers,
				mockGroups,
				mockStories,
			)

			mockUsers.EXPECT().UserFindByID(ctx, userID).Return(&model.User{
				ID:                 userID,
				CustomerID:         tt.customerID,
				SubscriptionFinish: &tt.subscriptionFinish,
				SubscriptionStatus: tt.subscriptionStatus,
				PriceID:            tt.priceID,
				MauLimit:           tt.mau,
			}, nil)

			limit, err := service.GetUserMauLimit(ctx, userID)
			assert.NoError(t, err)
			assert.Equal(t, tt.result, limit)
		})
	}
}
