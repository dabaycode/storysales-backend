package repository

import (
	"context"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/clickdb"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Apps interface {
	AppCreate(ctx context.Context, input model.AppInputCreate) (primitive.ObjectID, error)
	AppFindByID(ctx context.Context, id primitive.ObjectID) (model.App, error)
	AppFindBySubscriptionID(ctx context.Context, subscriptionID string) (model.App, error)
	FindAppsByUserID(ctx context.Context, userID primitive.ObjectID) ([]model.App, error)
	AppFindByTokenSDK(ctx context.Context, tokenSDK string) (model.App, error)
	AppUpdate(ctx context.Context, input model.AppInputUpdate, id primitive.ObjectID) error
	Update(ctx context.Context, filter, update *bson.M) error
	AppDelete(ctx context.Context, appID primitive.ObjectID) error
	AppWhere(ctx context.Context, filter *bson.M) ([]model.App, error)
	StoriesCountByApp(ctx context.Context, appObjectID primitive.ObjectID) (model.StoryCount, error)
	StoriesCountByUser(ctx context.Context, userID primitive.ObjectID) ([]model.AppStoriesCountResponse, error)
}

type AuthTokens interface {
	CreateAuthToken(ctx context.Context, input model.AuthToken) (primitive.ObjectID, error)
	FindAuthToken(ctx context.Context, input model.AuthTokenRefreshAndUserInput) (model.AuthToken, error)
	FindAuthTokenByRefreshToken(ctx context.Context, refreshToken string) (model.AuthToken, error)
	UpdateAuthToken(ctx context.Context, input model.AuthToken) error
	DeleteAuthToken(ctx context.Context, input model.AuthTokenRefreshAndUserInput) error
	UpdateExpirationTimeAllAuthToken(ctx context.Context, userID primitive.ObjectID) error
}

type TimeCodes interface {
	CreateTimeCode(ctx context.Context, input model.TimeCode) (primitive.ObjectID, error)
	UpdateTimeCodeByID(ctx context.Context, input model.TimeCodeUseInput) (*model.TimeCode, error)
	FindTimeCodeByCode(ctx context.Context, code string) (*model.TimeCode, error)
	FindTimeCodeByUser(ctx context.Context, userID primitive.ObjectID) (*model.TimeCode, error)
}

type Users interface {
	CreateUser(ctx context.Context, input model.User) (primitive.ObjectID, error)
	FindUserByEmailAndPassword(ctx context.Context, input model.UserSignInInput) (model.User, error)
	FindUserByEmail(ctx context.Context, email string) (model.User, error)
	UserFindByCustomerID(ctx context.Context, customerID string) (model.User, error)
	UpdateUserPassword(ctx context.Context, input model.UserPasswordInput) (primitive.ObjectID, error)
	UserFindByID(ctx context.Context, id primitive.ObjectID) (*model.User, error)
	UserWhoAmI(ctx context.Context, id primitive.ObjectID) (*model.UserWhoAmIResponse, error)
	UserConfirm(ctx context.Context, id primitive.ObjectID) error
	UpdateUser(ctx context.Context, filter, update *bson.M) error
	/// Needs to reset state in the beginning of the month
	GlobalMauReset(ctx context.Context) error
	UpdateMauNotificationStage(ctx context.Context, id primitive.ObjectID, stage model.UserMauNotificationStage) error
}

type Groups interface {
	GroupIndex(ctx context.Context, query bson.M) ([]model.Group, error)
	GroupCreate(ctx context.Context, input *model.GroupInputCreate) (primitive.ObjectID, error)
	GroupShow(ctx context.Context, id primitive.ObjectID) (*model.Group, error)
	GroupUpdate(ctx context.Context, id primitive.ObjectID, input *model.GroupInputUpdate) error
	GroupDelete(ctx context.Context, appObjectID, groupObjectID primitive.ObjectID) error
	GroupWhere(ctx context.Context, filter *bson.M) ([]model.Group, error)
	GroupUpdates(ctx context.Context, filter, update *bson.M) error
}

type Collaborations interface {
	CollaborationIndex(ctx context.Context, appID primitive.ObjectID) ([]model.Collaboration, error)
	CollaborationCreate(ctx context.Context, input *model.CollaborationInputCreate) (primitive.ObjectID, error)
	CollaborationUpdate(ctx context.Context, appID, id primitive.ObjectID, input *model.CollaborationInputUpdate) error
	CollaborationDelete(ctx context.Context, appID, id primitive.ObjectID) error
	CollaborationShow(ctx context.Context, appID, id primitive.ObjectID, status model.CollaborationStatus) (*model.Collaboration, error)
	CollaborationUpdateCollaboratorID(ctx context.Context, email string, userID primitive.ObjectID) error
	CollaborationWhere(ctx context.Context, filter *bson.M) ([]model.Collaboration, error)
	CollaboratorsCount(ctx context.Context, filter *bson.M) (int64, error)
}

type Storages interface {
	StorageFindByIDCreatorID(ctx context.Context, id, creatorID primitive.ObjectID) (*model.Storage, error)
	StorageCreate(ctx context.Context, input *model.StorageInputCreate) (primitive.ObjectID, error)
	StorageUpdate(ctx context.Context, id, creatorID primitive.ObjectID, input *model.StorageInputUpdate) error
	StorageDelete(ctx context.Context, id, creatorID primitive.ObjectID) error
}

type Stories interface {
	StoryIndex(ctx context.Context, groupID primitive.ObjectID) ([]model.StoryAPIResponse, error)
	StoryCreate(ctx context.Context, input *model.StoryInputCreate) (primitive.ObjectID, error)
	StoryUpdate(ctx context.Context, id primitive.ObjectID, input *model.StoryInputUpdate) error
	StoryDelete(ctx context.Context, id primitive.ObjectID) error
	StoryShow(ctx context.Context, id primitive.ObjectID) (*model.StoryAPIResponse, error)
	StoryUpdates(ctx context.Context, filter *bson.M, update *bson.M) error
	StoryDataIndex(ctx context.Context, storyID primitive.ObjectID) (map[string]model.StoryData, error)
	StoryDataShow(ctx context.Context, storyID primitive.ObjectID, locale string) (*model.StoryData, error)
	StoryDataUpdate(ctx context.Context, storyID primitive.ObjectID, storyData map[string]model.StoryData) error
	StoryDataUpdateWithLanguage(ctx context.Context, storyID primitive.ObjectID, data model.StoryData, locale string) error
	UpdateStatusesByLocale(ctx context.Context, groupID primitive.ObjectID, storyStatus, locale string) error
	UpdateStatusesToActiveByLocale(ctx context.Context, groupID primitive.ObjectID, locale string) error
	DeactivateStories(ctx context.Context, groupIDs []primitive.ObjectID) (int64, error)
	ActivateStories(ctx context.Context, groupIDs []primitive.ObjectID) (int64, error)
	ActivateAllStories(ctx context.Context) (int64, error)
}

type Reactions interface {
	ReactionCreate(ctx context.Context, input *model.ReactionInputCreate) error
	GetStatistics(ctx context.Context, query bson.M, options ...*options.FindOptions) ([]model.Reaction, error)
	Delete(ctx context.Context, query bson.M) error
}

type Shorts interface {
	ShortFindByID(ctx context.Context, id primitive.ObjectID) (*model.Short, error)
	ShortCreate(ctx context.Context, input *model.ShortInputCreate) (primitive.ObjectID, error)
}

type ReactionsStatistic interface {
	ButchInsert(ctx context.Context, dataReactions []model.Reaction) error

	// Select(ctx context.Context, query string) ([]model.ReactionCh, error)
	SelectCount(ctx context.Context, query string) (uint64, error)
	SelectStatisticCount(ctx context.Context, query string) ([]model.StatisticCountStruct, error)

	ActiveUsersByApp(ctx context.Context, appID string, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error)
	ActiveUsersByOwner(ctx context.Context, userID string, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error)
	ReportByApp(ctx context.Context, appID string, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error)
	ReportByOwner(ctx context.Context, ownerID string, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error)
	MonthlyActiveUsersReport(ctx context.Context, startDate, endDate time.Time) ([]model.AnalyticsReportItem, error)
	MonthlyActiveUsers(ctx context.Context, userID string, startDate, endDate time.Time) (uint64, error)

	GroupsStatistic(ctx context.Context, groupIDs []string, startDate, endDate string) ([]model.AnalyticsGroup, error)
	StoriesStatistic(ctx context.Context, storyIDs []string, startDate, endDate string) ([]model.AnalyticsStory, error)
	WidgetsByStory(ctx context.Context, storyID string, startDate, endDate time.Time) ([]model.AnalyticsWidget, error)
}

type Repositories struct {
	Apps               Apps
	AuthTokens         AuthTokens
	TimeCodes          TimeCodes
	Groups             Groups
	Collaborations     Collaborations
	Storages           Storages
	Stories            Stories
	Reactions          Reactions
	Shorts             Shorts
	Users              Users
	ReactionsStatistic ReactionsStatistic
}

func NewRepository(mdb *mongo.Database, cdb *driver.Conn) *Repositories {
	return &Repositories{
		Apps:               mongodb.NewAppRepo(mdb),
		AuthTokens:         mongodb.NewAuthTokenRepo(mdb),
		TimeCodes:          mongodb.NewTimeCodeRepo(mdb),
		Groups:             mongodb.NewGroupRepo(mdb),
		Collaborations:     mongodb.NewCollaborationRepo(mdb),
		Storages:           mongodb.NewStorageRepo(mdb),
		Stories:            mongodb.NewStoryRepo(mdb),
		Reactions:          mongodb.NewReactionRepo(mdb),
		Shorts:             mongodb.NewShortRepo(mdb),
		Users:              mongodb.NewUserRepo(mdb),
		ReactionsStatistic: clickdb.NewReactionsStatistic(cdb),
	}
}
