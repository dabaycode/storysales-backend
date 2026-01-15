package main

import (
	"context"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg, err := prepare.Config()
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	mdb, err := prepare.Mongo(cfg.MongoConfig)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	cdb, err := prepare.Click(cfg.ClickConfig)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	r := repository.NewRepository(mdb, cdb)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reactions, err := r.Reactions.GetStatistics(ctx, bson.M{}, options.Find().SetSort(bson.D{{"created_at", 1}}).SetLimit(cfg.ClickConfig.BatchSize))
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	if len(reactions) == 0 {
		logrus.Infof("No reactions to transfer")
		return
	}
	logrus.Infof("Transferring %d reactions", len(reactions))

	err = r.ReactionsStatistic.ButchInsert(ctx, reactions)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	reactionIDs := make([]primitive.ObjectID, 0)
	for _, r := range reactions {
		reactionIDs = append(reactionIDs, r.ID)
	}

	query := bson.M{
		"_id": bson.M{"$in": reactionIDs},
	}
	err = r.Reactions.Delete(ctx, query)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	return
}
