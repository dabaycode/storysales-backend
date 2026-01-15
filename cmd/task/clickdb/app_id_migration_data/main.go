package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	args := os.Args
	banchSize := int64(100)
	if len(args) > 0 {
		if size, err := strconv.Atoi(args[0]); err == nil {
			banchSize = int64(size)
		}
	}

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

	storyTable := "story_reactions"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	appIDs, err := fetchAppIDs(ctx, mdb)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	err = updateClickHouseData(ctx, *cdb, cfg.ClickConfig.Database, storyTable, banchSize, appIDs)
	if err != nil {
		logrus.Fatalf(err.Error())
	}

	return
}

func fetchAppIDs(ctx context.Context, mdb *mongo.Database) (map[string]string, error) {
	groups := make([]model.Group, 0)
	cursor, err := mdb.Collection(mongodb.CollectionGroups).Find(ctx, bson.M{})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return make(map[string]string), nil
		}

		logrus.Error(err)
		return make(map[string]string), err
	}

	if err := cursor.All(ctx, &groups); err != nil {
		return make(map[string]string), err
	}

	result := make(map[string]string, len(groups))
	for _, group := range groups {
		result[group.ID.Hex()] = group.AppID.Hex()
	}
	return result, nil

}

func updateClickHouseData(ctx context.Context, cdb driver.Conn, database string, table string, batchSize int64, ids map[string]string) error {
	groupIDs := make([]string, 0, batchSize)
	appIDs := make([]string, 0, batchSize)
	count := 0

	for groupID, appID := range ids {
		groupIDs = append(groupIDs, groupID)
		appIDs = append(appIDs, appID)

		if len(groupIDs) == int(batchSize) {
			err := updateClickHouseDataBatch(ctx, cdb, database, table, groupIDs, appIDs)
			if err != nil {
				return err
			}
			count += len(groupIDs)
			logrus.Infof("Updated %d records", count)
			groupIDs = groupIDs[:0]
			appIDs = appIDs[:0]
		}
	}

	if len(groupIDs) > 0 {
		err := updateClickHouseDataBatch(ctx, cdb, database, table, groupIDs, appIDs)
		if err != nil {
			return err
		}
		count += len(groupIDs)
		logrus.Infof("Updated %d records", count)
	}

	return nil
}

func updateClickHouseDataBatch(ctx context.Context, cdb driver.Conn, database string, table string, groupIDs, appIDs []string) error {
	if len(groupIDs) != len(appIDs) {
		return errors.New("groupIDs and appIDs must have the same length")
	}

	query := fmt.Sprintf(`
		ALTER TABLE %s.%s
		UPDATE app_id = CASE 
	`, database, table)

	for i := range groupIDs {
		query += fmt.Sprintf("WHEN group_id = '%s' THEN '%s' ", groupIDs[i], appIDs[i])
	}
	query += `
		END
		WHERE group_id IN (`
	query += "'" + strings.Join(groupIDs, "','") + "'"
	query += ");"

	err := cdb.Exec(ctx, query)
	if err != nil {
		logrus.Warnf("Query failed: %s", query)
		return err
	}
	return nil
}
