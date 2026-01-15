package main

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

func main() {
	cfg, err := prepare.Config()
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	db, err := prepare.Mongo(cfg.MongoConfig)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	for collectionName, indxs := range tasks() {
		err = createIndex(db, collectionName, indxs)
		if err != nil {
			fmt.Println(err.Error())
		}
	}

	for collectionName, _ := range tasks() {
		fmt.Println(collectionName)
		indx, err := indexes(db, collectionName)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		fmt.Println(fmt.Sprintf("%+v", indx))
	}

	return
}

func createIndex(db *mongo.Database, collectionName string, indxs []mongo.IndexModel) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	collection := db.Collection(collectionName)
	opts := options.CreateIndexes().SetMaxTime(10 * time.Second)
	_, err := collection.Indexes().CreateMany(ctx, indxs, opts)

	return err
}

func tasks() map[string][]mongo.IndexModel {
	t := map[string][]mongo.IndexModel{}
	t[mongodb.CollectionApps] = []mongo.IndexModel{{Keys: bson.M{"user_id": 1}}}
	t[mongodb.CollectionApps] = []mongo.IndexModel{{Keys: bson.M{"subscription_id": 1}, Options: options.Index().SetUnique(true)}}
	t[mongodb.CollectionAuthTokens] = []mongo.IndexModel{{Keys: bson.M{"user_id": 1}}}
	t[mongodb.CollectionCollaborations] = []mongo.IndexModel{{Keys: bson.M{"creator_id": 1}}, {Keys: bson.M{"collaborator_id": 1}}, {Keys: bson.M{"app_id": 1}}}
	t[mongodb.CollectionGroups] = []mongo.IndexModel{{Keys: bson.M{"app_id": 1}}, {Keys: bson.M{"user_id": 1}}}
	t[mongodb.CollectionReactions] = []mongo.IndexModel{{Keys: bson.M{"group_id": 1}}, {Keys: bson.M{"story_id": 1}}, {Keys: bson.M{"widget_id": 1}}, {Keys: bson.M{"user_id": 1}}, {Keys: bson.M{"type": 1}}}
	t[mongodb.CollectionTimeCodes] = []mongo.IndexModel{{Keys: bson.M{"user_id": 1}}, {Keys: bson.M{"code": 1}}}
	t[mongodb.CollectionStories] = []mongo.IndexModel{{Keys: bson.M{"creator_id": 1}}, {Keys: bson.M{"group_id": 1}}}
	t[mongodb.CollectionUsers] = []mongo.IndexModel{{Keys: bson.M{"email": 1}, Options: options.Index().SetUnique(true)}}
	t[mongodb.CollectionUsers] = []mongo.IndexModel{{Keys: bson.M{"customer_id": 1}, Options: options.Index().SetUnique(true)}}

	return t
}

func indexes(db *mongo.Database, collectionName string) ([]bson.M, error) {
	collection := db.Collection(collectionName)
	indexView := collection.Indexes()
	opts := options.ListIndexes().SetMaxTime(2 * time.Second)
	cursor, err := indexView.List(context.TODO(), opts)

	var result []bson.M
	err = cursor.All(context.TODO(), &result)

	return result, err
}
