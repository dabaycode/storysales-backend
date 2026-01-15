package service

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v81"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"gitlab.com/softeamapps/storysdk-backend/pkg/auth"
	"gitlab.com/softeamapps/storysdk-backend/pkg/browser"
	"gitlab.com/softeamapps/storysdk-backend/pkg/hash"
	"gitlab.com/softeamapps/storysdk-backend/pkg/oauth"
	"gitlab.com/softeamapps/storysdk-backend/pkg/onesignal"
	"gitlab.com/softeamapps/storysdk-backend/pkg/uploader"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type App interface {
	AppCreate(ctx context.Context, input model.AppInputCreate, userID primitive.ObjectID) (*model.App, error)
	AppFindByID(ctx context.Context, id string) (model.App, error)
	AppShowWithUserData(ctx context.Context, id string, userID primitive.ObjectID) (*model.AppShowWithUserData, error)
	AppFindByTokenSDK(ctx context.Context, tokenSDK string) (model.App, error)
	AppIndex(ctx context.Context, userID primitive.ObjectID) ([]model.App, error)
	AppUpdate(ctx context.Context, input model.AppInputUpdate, appID string, userID primitive.ObjectID) error
	AppDelete(ctx context.Context, id string, userID primitive.ObjectID) error
	AppStoriesCount(ctx context.Context, userID primitive.ObjectID) ([]model.AppStoriesCountResponse, error)

	AppByTokenSDKUpdatedAt(ctx context.Context, tokenSDK string) (time.Time, error)
}

type Auth interface {
	SignUp(ctx context.Context, input model.UserSignUpInput) (*model.AuthTokenResponse, error)
	SignIn(ctx context.Context, input model.UserSignInInput, bearerToken string) (*model.AuthTokenResponse, error)
	UpdateRefreshToken(ctx context.Context, input model.AuthTokenRefreshAndUserInput) (*model.AuthTokenResponse, error)
	Logout(ctx context.Context, input model.AuthTokenRefreshAndUserInput) error
	ResetPassword(ctx context.Context, input model.UserEmailInput) error
	NewPassword(ctx context.Context, input model.UserNewPasswordInput) (*model.AuthTokenResponse, error)
	FindUserByRefreshToken(ctx context.Context, refreshToken string) (*model.User, error)
	ConfirmEmail(ctx context.Context, code string) (*model.AuthTokenResponse, error)
	SendConfirmEmail(ctx context.Context, userID primitive.ObjectID) error
	ResendConfirmEmail(ctx context.Context, input *model.UserEmailInput) error
	RandToken() string
	GoogleLogin(ctx context.Context, state string) string
	GoogleCallback(ctx context.Context, localState, googleState, googleCode string) (*model.AuthTokenResponse, error)
	MicrosoftLogin(ctx context.Context, state string) string
	MicrosoftCallback(ctx context.Context, localState, microsoftState, microsoftCode string) (*model.AuthTokenResponse, error)
}

type Collaboration interface {
	CollaborationIndex(ctx context.Context, appID string, userID primitive.ObjectID) ([]model.Collaboration, error)
	CollaborationCreate(ctx context.Context, appID string, userID primitive.ObjectID, input *model.CollaborationInputCreate) (*model.CollaboratorResponse, error)
	CollaborationUpdate(ctx context.Context, appID, collaborationID string, userID primitive.ObjectID, input *model.CollaborationInputUpdate) (*model.CollaboratorResponse, error)
	CollaborationDelete(ctx context.Context, appID, collaborationID string, userID primitive.ObjectID) error
	CollaborationEmailUpdateStatus(ctx context.Context, appID, collaborationID string, status model.CollaborationStatus) error
	CollaborationResend(ctx context.Context, appID, collaborationID string, userID primitive.ObjectID) error
}

type Group interface {
	GroupIndex(ctx context.Context, appID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) ([]model.Group, error)
	GroupCreate(ctx context.Context, appID string, userID primitive.ObjectID, input *model.GroupInputCreate) (*model.Group, error)
	GroupShow(ctx context.Context, appID, groupID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) (*model.Group, error)
	GroupUpdate(ctx context.Context, appID, groupID string, userID primitive.ObjectID, input *model.GroupInputUpdate) (*model.Group, error)
	GroupDelete(ctx context.Context, appID, groupID string, userID primitive.ObjectID) error
	GroupToGroupSDK(group *model.Group, locale string) model.GroupSDKResponse
	GroupTemplateIndex(ctx context.Context) ([]model.Group, error)
	GroupTemplateCreate(ctx context.Context, userID primitive.ObjectID, input *model.GroupInputCreate) (*model.Group, error)
	GroupTemplateShow(ctx context.Context, groupTemplateID string) (*model.Group, error)
	GroupTemplateUpdate(ctx context.Context, groupTemplateID string, input *model.GroupInputUpdate) (*model.Group, error)
	GroupTemplateDelete(ctx context.Context, groupTemplateID string) error
	GroupById(ctx context.Context, groupID string) (*model.Group, error)

	GroupIndexUpdatedAt(ctx context.Context, appID string) (time.Time, error)
	GroupShowUpdatedAt(ctx context.Context, groupID string) (time.Time, error)
}

type Storage interface {
	StorageCreate(ctx context.Context, userID primitive.ObjectID, input *model.StorageInputCreate, file *model.SingleFile) (*model.StorageResponse, error)
	StorageUpdate(ctx context.Context, storageID string, userID primitive.ObjectID, input *model.StorageInputUpdate, file *model.SingleFile) (*model.StorageResponse, error)
	StorageShow(ctx context.Context, storageID string, userID primitive.ObjectID) (*model.StorageResponse, error)
	StorageDelete(ctx context.Context, storageID string, userID primitive.ObjectID) error
}

type Story interface {
	StoryIndex(ctx context.Context, appID, groupID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) ([]model.StoryAPIResponse, error)
	StoryCreate(ctx context.Context, appID, groupID string, userID primitive.ObjectID, input *model.StoryInputCreate) (*model.StoryAPIResponse, error)
	StoryShow(ctx context.Context, appID, groupID, storyID string, userID primitive.ObjectID, statistic, dateFrom, dateTo, locale string, sdkAuth bool) (*model.StoryAPIResponse, error)
	StoryUpdate(ctx context.Context, appID, groupID, storyID string, userID primitive.ObjectID, input *model.StoryInputUpdate) (*model.StoryAPIResponse, error)
	StoryDelete(ctx context.Context, appID, groupID, storyID string, userID primitive.ObjectID) error
	StoryToSDK(story *model.StoryAPIResponse, locale string) model.StorySDKResponse
	GroupTemplateStoryIndex(ctx context.Context, groupTemplateID string) ([]model.StoryAPIResponse, error)
	GroupTemplateStoryCreate(ctx context.Context, groupTemplateID string, userID primitive.ObjectID, input *model.StoryInputCreate) (*model.StoryAPIResponse, error)
	GroupTemplateStoryShow(ctx context.Context, groupTemplateID, groupTemplateStoryID string) (*model.StoryAPIResponse, error)
	GroupTemplateStoryUpdate(ctx context.Context, groupTemplateID, groupTemplateStoryID string, input *model.StoryInputUpdate) (*model.StoryAPIResponse, error)
	GroupTemplateStoryDelete(ctx context.Context, groupTemplateID, groupTemplateStoryID string) error
	StoryUpdateStatuses(ctx context.Context, appID, groupID string, userID primitive.ObjectID, input *model.StoryUpdateStatusesRequest) error
	GroupTemplateStoryUpdateStatuses(ctx context.Context, groupID string, input *model.StoryUpdateStatusesRequest) error

	StoryIndexUpdatedAt(ctx context.Context, appID, groupID string, userID primitive.ObjectID, sdkAuth bool) (time.Time, error)
}

type Static interface {
	HtmlToImage(ctx context.Context, input *browser.Html2Image) (string, error)
}

type Stripe interface {
	FindOrCreateCustomer(ctx context.Context, userID primitive.ObjectID) (*stripe.Customer, error)
	FindCustomer(ctx context.Context, user *model.User) (*stripe.Customer, error)
	CreateCustomer(ctx context.Context, user *model.User) (*stripe.Customer, error)
	GetMauProduct(ctx context.Context) (*stripe.Product, error)
	Prices(ctx context.Context, productID string) ([]*stripe.Price, error)
	PaymentMethods(ctx context.Context, userID primitive.ObjectID) ([]*stripe.PaymentMethod, error)
	GetSubscriptions(ctx context.Context, userID primitive.ObjectID) ([]*stripe.Subscription, error)
	ShowSubscription(ctx context.Context, userID primitive.ObjectID, subscriptionID string) (*stripe.Subscription, error)
	ResumeSubscription(ctx context.Context, userID primitive.ObjectID, inp *model.StripeSubscriptionResumeRequest) (*stripe.Subscription, error)
	CreateSubscription(ctx context.Context, userID primitive.ObjectID, createSubscriptionRequest *model.CreateStripeSubscriptionRequest) (*stripe.Subscription, error)
	PauseSubscription(ctx context.Context, userID primitive.ObjectID, stripeSubscriptionID string) (*stripe.Subscription, error)
	UnpauseSubscription(ctx context.Context, userID primitive.ObjectID, stripeSubscriptionID string) (*stripe.Subscription, error)
	CancelSubscription(ctx context.Context, userID primitive.ObjectID, cancelSubscriptionRequest *model.StripeSubscriptionCancelRequest) (*stripe.Subscription, error)
	CreateCheckoutSession(ctx context.Context, userID primitive.ObjectID, inp *model.CreateStripeCheckoutSessionRequest) (*stripe.CheckoutSession, error)
	HandleWebhook(ctx context.Context, payload []byte, stripeSignature string) error
}

type Reaction interface {
	ReactionCreate(ctx context.Context, input *model.ReactionInputCreate, tokenSDK string) error
	ReactionFindBy(ctx context.Context, input *model.ReactionFindBy) (map[string]float64, error)
	ReactionStatisticFindBy(ctx context.Context, input *model.ReactionFindBy) (map[string]float64, error)
	ReactionStatisticFindByCreate(ctx context.Context, input *model.ReactionFindBy, val string) (map[string]float64, error)
}

type Analytics interface {
	UsersByUser(ctx context.Context, userID primitive.ObjectID, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error)
	UsersByApp(ctx context.Context, appID primitive.ObjectID, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error)
	AppsByUser(ctx context.Context, userID primitive.ObjectID, startDate, endDate time.Time) (*model.AnalyticsApps, error)
	ReportByApp(ctx context.Context, appID primitive.ObjectID, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error)
	ReportByOwner(ctx context.Context, ownerID primitive.ObjectID, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error)
	WidgetsByStory(ctx context.Context, storyID primitive.ObjectID, startDate, endDate time.Time) (map[string]*model.WidgetStatistic, error)
}

type Short interface {
	ShortCreate(ctx context.Context, userID primitive.ObjectID, input *model.ShortInputCreate) (*model.ShortResponse, error)
	ShortFindByID(ctx context.Context, shortID string) (*model.ShortResponse, error)
}

type User interface {
	WhoAmI(ctx context.Context, userID primitive.ObjectID) (*model.UserWhoAmIResponse, error)
	UpdateUserFullName(ctx context.Context, userID primitive.ObjectID, input *model.UserUpdateFullNameRequest) error
}

type UsageControl interface {
	/// Get user MAU limit
	GetUserMauLimit(ctx context.Context, userID primitive.ObjectID) (uint64, error)
	/// Get user MAU usage
	GetUserMau(ctx context.Context, userID primitive.ObjectID) (uint64, error)
	/// Returns true if user has a subscription
	GetPremiumStatus(ctx context.Context, userID primitive.ObjectID) (bool, error)

	DeactivateStories(ctx context.Context, userID primitive.ObjectID) (int64, error)
	ActivateStories(ctx context.Context, userID primitive.ObjectID) (int64, error)

	/// Send message to user stories has been unpublished
	NotifyBlockedUser(ctx context.Context, userID primitive.ObjectID) error
	/// Send message to user stories has been published again
	NotifyUnblockedUser(ctx context.Context, userID primitive.ObjectID) error
	/// Send message to user has reached MAU limit
	SendMauAlert(ctx context.Context, userID primitive.ObjectID, mauUsage uint64, mauLimit uint64) error
	/// Send message to user about MAU limit
	SendMauWarning(ctx context.Context, userID primitive.ObjectID, mauUsage uint64, mauLimit uint64) error
}

type Service struct {
	App
	Auth
	Collaboration
	Group
	Static
	Storage
	Story
	Stripe
	Reaction
	Analytics
	Short
	User
	UsageControl
}

func NewService(
	repos *repository.Repositories,
	googleOAuth *oauth.GoogleClient,
	microsoftOAuth *oauth.MicrosoftClient,
	tokenManager *auth.Manager,
	hasher *hash.Manager,
	oneSignal *onesignal.Client,
	s3 *uploader.Client,
	ablt *ability.Ability,
	cfg *config.Config,
) *Service {
	control := NewUsageControlService(cfg, repos.ReactionsStatistic, repos.Users, repos.Groups, repos.Stories)
	stripeService := NewStripeService(cfg.StripeConfig, repos.Users, control)

	return &Service{
		App:           NewAppService(repos.Apps, repos.Groups, repos.Stories, repos.Collaborations, repos.Users, ablt, stripeService),
		Auth:          NewAuthService(repos.Users, repos.AuthTokens, repos.TimeCodes, repos.Collaborations, googleOAuth, microsoftOAuth, tokenManager, hasher, oneSignal, cfg.HTTPConfig),
		Collaboration: NewCollaborationService(repos.Collaborations, repos.Users, repos.Apps, ablt, oneSignal, cfg.HTTPConfig),
		Group:         NewGroupService(repos.Groups, repos.ReactionsStatistic, ablt),
		Static:        NewStaticService(repos, s3),
		Storage:       NewStorageService(repos.Storages, s3),
		Story:         NewStoryService(repos.Stories, repos.ReactionsStatistic, ablt),
		Stripe:        stripeService,
		Reaction:      NewReactionService(repos.Reactions, repos.Apps, repos.ReactionsStatistic),
		Analytics:     NewAnalyticsService(repos.Users, repos.Reactions, repos.Apps, repos.ReactionsStatistic),
		Short:         NewShortService(repos.Shorts),
		User:          NewUserService(repos.Users),
		UsageControl:  control,
	}
}

func stringToObjectID(stringID, key string) (primitive.ObjectID, error) {
	objID, err := primitive.ObjectIDFromHex(stringID)
	if err != nil {
		err = errors.New(key + " id is of invalid type")
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return objID, nil
}
