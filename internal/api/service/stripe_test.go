package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	repository_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mock"
	service_mock "gitlab.com/softeamapps/storysdk-backend/internal/api/service/mock"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func loadTestJSON(t *testing.T, filename string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + filename)
	if err != nil {
		t.Fatalf("failed to read test data file %s: %v", filename, err)
	}
	return string(data)
}

func TestParsingSubscriptionEvent(t *testing.T) {
	t.Parallel()
	secret := "webhook_secret"

	defaultLimit := uint64(1000)

	tests := []struct {
		name                  string
		payload               string
		event                 string
		customerID            string
		currentSubscriptionID string
		mauLimit              uint64

		notifiedBlockedUser   bool
		notifiedUnblockedUser bool
		deactivatedStories    bool
		activatedStories      bool
		changedStories        int64
		userMau               uint64
		userLimit             uint64
		updateBson            *bson.M
	}{
		{
			name:             "CreateSubscription",
			payload:          loadTestJSON(t, "stripe_webhook_mau_created.json"),
			event:            "customer.subscription.created",
			customerID:       "cus_PXkelB88JdDz3b",
			mauLimit:         4500,
			activatedStories: true,
			userMau:          3000,
			userLimit:        4500,
			updateBson: &bson.M{
				"mau_limit":           uint64(4500),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1737647698),
				"subscription_id":     "sub_1QZDyAFLYsyvFmseihFWttgu",
				"subscription_start":  int64(1734969298),
				"subscription_status": "active",
			},
		},
		{
			name:                  "CreateSubscriptionWithBlocked",
			payload:               loadTestJSON(t, "stripe_webhook_mau_created.json"),
			event:                 "customer.subscription.created",
			customerID:            "cus_PXkelB88JdDz3b",
			mauLimit:              4500,
			activatedStories:      true,
			notifiedUnblockedUser: true,
			changedStories:        1,
			userMau:               3000,
			userLimit:             4500,
			updateBson: &bson.M{
				"mau_limit":           uint64(4500),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1737647698),
				"subscription_id":     "sub_1QZDyAFLYsyvFmseihFWttgu",
				"subscription_start":  int64(1734969298),
				"subscription_status": "active",
			},
		},
		{
			name:             "UpgradeSubscription",
			payload:          loadTestJSON(t, "stripe_webhook_mau_updated.json"),
			event:            "customer.subscription.updated",
			customerID:       "cus_PXkelB88JdDz3b",
			mauLimit:         2500000,
			activatedStories: true,
			updateBson: &bson.M{
				"mau_limit":           uint64(2500000),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1739790247),
				"subscription_id":     "sub_1QiDLPFLYsyvFmsefty5FE3a",
				"subscription_start":  int64(1737111847),
				"subscription_status": "active",
			},
		},
		{
			name:                  "UpgradeSubscriptionWithBlocked",
			payload:               loadTestJSON(t, "stripe_webhook_mau_updated.json"),
			event:                 "customer.subscription.updated",
			customerID:            "cus_PXkelB88JdDz3b",
			mauLimit:              2500000,
			activatedStories:      true,
			notifiedUnblockedUser: true,
			changedStories:        1,
			userMau:               6000,
			userLimit:             2500000,
			updateBson: &bson.M{
				"mau_limit":           uint64(2500000),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1739790247),
				"subscription_id":     "sub_1QiDLPFLYsyvFmsefty5FE3a",
				"subscription_start":  int64(1737111847),
				"subscription_status": "active",
			},
		},
		{
			name:                  "CancelSubscriptionUntilEndOfPeriod",
			payload:               loadTestJSON(t, "stripe_webhook_mau_cancelled_with_period.json"),
			event:                 "customer.subscription.deleted",
			customerID:            "cus_PXkelB88JdDz3b",
			currentSubscriptionID: "sub_1QZDyAFLYsyvFmseihFWttgu",
			mauLimit:              10000,
			activatedStories:      true,
			userMau:               6000,
			userLimit:             10000,
			updateBson: &bson.M{
				"mau_limit":           uint64(10000),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1737647698),
				"subscription_id":     "sub_1QZDyAFLYsyvFmseihFWttgu",
				"subscription_start":  int64(1734969298),
				"subscription_status": "active",
			},
		},
		{
			name:                  "CancelSubscriptionImmediately",
			payload:               loadTestJSON(t, "stripe_webhook_mau_cancelled_now.json"),
			event:                 "customer.subscription.deleted",
			customerID:            "cus_PXkelB88JdDz3b",
			currentSubscriptionID: "sub_1QZDyAFLYsyvFmseihFWttgu",
			mauLimit:              defaultLimit,
			activatedStories:      true,
			userMau:               0,
			userLimit:             defaultLimit,
			updateBson: &bson.M{
				"mau_limit":           uint64(defaultLimit),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1737647698),
				"subscription_id":     "sub_1QZDyAFLYsyvFmseihFWttgu",
				"subscription_start":  int64(1734969298),
				"subscription_status": "canceled",
			},
		},
		{
			name:                  "CancelSubscriptionImmediatelyButNotCurrent",
			payload:               loadTestJSON(t, "stripe_webhook_mau_cancelled_now_another_id.json"),
			event:                 "customer.subscription.deleted",
			customerID:            "cus_PXkelB88JdDz3b",
			currentSubscriptionID: "sub_1QZDyAFLYsyvFmseihFWttgu",
			mauLimit:              10000,
			userMau:               6000,
			userLimit:             10000,
		},
		{
			name:                  "CancelSubscriptionImmediatelyWithBlock",
			payload:               loadTestJSON(t, "stripe_webhook_mau_cancelled_now.json"),
			event:                 "customer.subscription.deleted",
			customerID:            "cus_PXkelB88JdDz3b",
			currentSubscriptionID: "sub_1QZDyAFLYsyvFmseihFWttgu",
			mauLimit:              defaultLimit,
			deactivatedStories:    true,
			notifiedBlockedUser:   true,
			changedStories:        1,
			userMau:               defaultLimit + 1000,
			userLimit:             defaultLimit,
			updateBson: &bson.M{
				"mau_limit":           uint64(defaultLimit),
				"price_id":            "price_1QZDtTFLYsyvFmsewfPMWK4r",
				"subscription_finish": int64(1737647698),
				"subscription_id":     "sub_1QZDyAFLYsyvFmseihFWttgu",
				"subscription_start":  int64(1734969298),
				"subscription_status": "canceled",
			},
		},
		{
			name:                  "IncidentWithStoriesBlockingAfterWebhook",
			payload:               loadTestJSON(t, "stripe_webhook_incident_story_desctivation.json"),
			event:                 "customer.subscription.updated",
			customerID:            "cus_PXlD69JTfnAEl7",
			currentSubscriptionID: "sub_1Qk2pRFLYsyvFmseeGffdLXz",
			deactivatedStories:    false,
			activatedStories:      true,
			userMau:               900000,
			updateBson: &bson.M{
				"mau_limit":           uint64(0),
				"price_id":            "price_1QjgfIFLYsyvFmseu6PN0W1m",
				"subscription_finish": int64(1745324081),
				"subscription_id":     "sub_1Qk2pRFLYsyvFmseeGffdLXz",
				"subscription_start":  int64(1742645681),
				"subscription_status": "active",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockControl := service_mock.NewMockUsageControl(ctrl)
			mockUsers := repository_mock.NewMockUsers(ctrl)

			config := &config.StripeConfig{
				SecretWebhook:       "webhook_secret",
				UsageProductID:      "prod_RS89fRQR2Gj1Qi",
				UnlimitedMauPriceID: "price_1QjgfIFLYsyvFmseu6PN0W1m",
				DefaultLimit:        defaultLimit,
			}

			userID := primitive.NewObjectID()
			mockUsers.EXPECT().UserFindByCustomerID(gomock.Any(), tt.customerID).Return(model.User{
				ID:                 userID,
				FullName:           "John Doe",
				PriceID:            "",
				SubscriptionID:     tt.currentSubscriptionID,
				SubscriptionStatus: "",
				SubscriptionStart:  nil,
				SubscriptionFinish: nil,
				CreatedAt:          time.Now(),
			}, nil).AnyTimes()

			mockControl.EXPECT().GetUserMau(gomock.Any(), userID).Return(tt.userMau, nil).AnyTimes()
			mockControl.EXPECT().GetUserMauLimit(gomock.Any(), userID).Return(tt.userLimit, nil).AnyTimes()

			if tt.updateBson != nil {
				mockUsers.EXPECT().UpdateUser(
					gomock.Any(),
					&bson.M{"_id": userID},
					EqBson(bson.M{"$set": *tt.updateBson}),
				).Return(nil).AnyTimes()
			}

			if tt.notifiedBlockedUser {
				mockControl.EXPECT().NotifyBlockedUser(gomock.Any(), userID).Return(nil)
			}
			if tt.notifiedUnblockedUser {
				mockControl.EXPECT().NotifyUnblockedUser(gomock.Any(), userID).Return(nil)
			}
			if tt.deactivatedStories {
				mockControl.EXPECT().DeactivateStories(gomock.Any(), userID).Return(tt.changedStories, nil)
			}
			if tt.activatedStories {
				mockControl.EXPECT().ActivateStories(gomock.Any(), userID).Return(tt.changedStories, nil)
			}

			service := NewStripeService(config, mockUsers, mockControl)

			payload := []byte(tt.payload)
			tm := time.Now()

			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write([]byte(fmt.Sprintf("%d", tm.Unix())))
			mac.Write([]byte("."))
			mac.Write(payload)
			signaturesum := mac.Sum(nil)
			signature := fmt.Sprintf("t=%d,v1=%x,v0=%x", tm.Unix(), signaturesum, signaturesum)

			ctx := context.Background()

			err := service.HandleWebhook(ctx, payload, signature)
			assert.NoError(t, err)
		})
	}
}

type bsonMatcher struct {
	expected bson.M
}

func (m bsonMatcher) Matches(x interface{}) bool {
	actual, ok := x.(*bson.M)
	if !ok {
		return false
	}
	// diff := deep.Equal(*actual, m.expected)
	// if diff != nil {
	// 	fmt.Println(diff)
	// 	return false
	// }
	// return true
	return reflect.DeepEqual(m.expected, *actual)
}

func (m bsonMatcher) String() string {
	return fmt.Sprintf("is equal to %v", m.expected)
}

func EqBson(expected bson.M) gomock.Matcher {
	return bsonMatcher{expected: expected}
}
