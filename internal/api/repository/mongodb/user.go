package mongodb

import (
	"context"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type UserRepo struct {
	db *mongo.Collection
}

func NewUserRepo(db *mongo.Database) *UserRepo {
	return &UserRepo{
		db: db.Collection(CollectionUsers),
	}
}

func (r *UserRepo) CreateUser(ctx context.Context, input model.User) (primitive.ObjectID, error) {
	res, err := r.db.InsertOne(ctx, input)
	if err != nil {
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	return res.InsertedID.(primitive.ObjectID), nil
}

func (r *UserRepo) FindUserByEmailAndPassword(ctx context.Context, input model.UserSignInInput) (model.User, error) {
	var user model.User
	err := r.db.FindOne(ctx, bson.M{"email": input.Email, "password": input.Password}).Decode(&user)
	if err != nil {
		logrus.Error(err)
	}

	return user, err
}

func (r *UserRepo) FindUserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := r.db.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		logrus.Error(err)
	}

	return user, err
}

func (r *UserRepo) UpdateUserPassword(ctx context.Context, input model.UserPasswordInput) (primitive.ObjectID, error) {
	var user model.User
	res := r.db.FindOneAndUpdate(
		ctx,
		bson.M{"_id": input.ID},
		bson.M{"$set": bson.M{"password": input.Password, "updated_at": time.Now()}},
	)

	err := res.Err()
	if err != nil {
		logrus.Error(err)
		return user.ID, err
	}

	err = res.Decode(&user)
	return user.ID, err
}

func (r *UserRepo) UserFindByID(ctx context.Context, id primitive.ObjectID) (*model.User, error) {
	var user model.User
	err := r.db.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		logrus.Error(err)
	}

	return &user, err
}

func (r *UserRepo) UserFindByCustomerID(ctx context.Context, customerID string) (model.User, error) {
	var user model.User
	err := r.db.FindOne(ctx, bson.M{"customer_id": customerID}).Decode(&user)
	if err != nil {
		logrus.Error(err)
	}

	return user, err
}

func (r *UserRepo) UserWhoAmI(ctx context.Context, id primitive.ObjectID) (*model.UserWhoAmIResponse, error) {
	var user model.UserWhoAmIResponse
	err := r.db.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		logrus.Error(err)
	}

	if user.Role == "" {
		user.Role = model.UserRoleMember
	}

	return &user, err
}

func (r *UserRepo) UserConfirm(ctx context.Context, id primitive.ObjectID) error {
	res := r.db.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"confirm": true, "updated_at": time.Now()}},
	)

	err := res.Err()
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *UserRepo) UpdateUser(ctx context.Context, filter, update *bson.M) error {
	res := r.db.FindOneAndUpdate(
		ctx,
		filter,
		update,
	)

	err := res.Err()
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (r *UserRepo) GlobalMauReset(ctx context.Context) error {
	filter := bson.M{
		"mau_usage": bson.M{"$ne": 0},
	}

	update := bson.M{
		"$set": bson.M{
			"mau_usage":              0,
			"mau_notification_stage": model.UserMauNotificationStageNone,
			"mau_notification_date":  time.Now(),
		},
	}

	_, err := r.db.UpdateMany(ctx, filter, update)
	if err != nil {
		logrus.Error(err)
	}
	return err
}

func (r *UserRepo) UpdateMauNotificationStage(ctx context.Context, id primitive.ObjectID, stage model.UserMauNotificationStage) error {
	filter := bson.M{
		"_id": id,
	}
	update := bson.M{
		"$set": bson.M{
			"mau_notification_stage": stage,
			"mau_notification_date":  time.Now(),
		},
	}
	res := r.db.FindOneAndUpdate(
		ctx,
		filter,
		update,
	)
	err := res.Err()
	if err != nil {
		logrus.Error(err)
	}
	return err
}
