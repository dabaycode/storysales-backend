package main

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, collectionName := range mongodb.Collections {
		collection := db.Collection(collectionName)
		_, err = collection.DeleteMany(ctx, bson.M{})
		if err != nil {
			fmt.Println(err.Error())
		}
	}

	return
}
