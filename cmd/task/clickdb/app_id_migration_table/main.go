package main

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
)

func main() {
	cfg, err := prepare.Config()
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

	err = insertStringColumnIfNeeded(ctx, *cdb, cfg.ClickConfig.Database, storyTable, "app_id", "reaction_id")
	if err != nil {
		logrus.Fatalf(err.Error())
	}
	err = insertStringColumnIfNeeded(ctx, *cdb, cfg.ClickConfig.Database, storyTable, "owner_id", "reaction_id")
	if err != nil {
		logrus.Fatalf(err.Error())
	}
	err = insertStringColumnIfNeeded(ctx, *cdb, cfg.ClickConfig.Database, storyTable, "os", "device")
	if err != nil {
		logrus.Fatalf(err.Error())
	}
}

func columnExists(ctx context.Context, cdb driver.Conn, database string, table string, column string) (bool, error) {
	query := fmt.Sprintf(`DESCRIBE TABLE %s.%s`, database, table)
	rows, err := cdb.Query(ctx, query)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var columnName, tp, defaultType, defaultExpression, comment, codec, ttl string
		if err := rows.Scan(&columnName, &tp, &defaultType, &defaultExpression, &comment, &codec, &ttl); err != nil {
			return false, err
		}
		if columnName == column {
			return true, nil
		}
	}
	return false, nil
}

func insertStringColumnIfNeeded(ctx context.Context, cdb driver.Conn, database string, table string, column string, after string) error {
	hasColumn, err := columnExists(ctx, cdb, database, table, column)
	if err != nil {
		return err
	}
	if hasColumn {
		logrus.Infof("%s column already exists", column)
		return nil
	} else {
		return insertStringColumn(ctx, cdb, database, table, column, after)
	}
}

func insertStringColumn(ctx context.Context, cdb driver.Conn, database string, table string, column string, after string) error {
	query := fmt.Sprintf(`ALTER TABLE %s.%s ADD COLUMN %s String AFTER %s`, database, table, column, after)
	return cdb.Exec(ctx, query)
}
