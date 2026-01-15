package prepare

import (
	"fmt"
	"os"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/database/click"
	"gitlab.com/softeamapps/storysdk-backend/pkg/database/mongodb"
	"go.mongodb.org/mongo-driver/mongo"
)

func Config() (*config.Config, error) {
	if os.Getenv("GIN_MODE") != "release" {
		err := godotenv.Load()
		fmt.Println("Loading .env file")
		if err != nil {
			logrus.Errorf("Error loading .env file")
		}
	}

	cfg := config.NewDefaultConfig()
	err := env.Parse(cfg)
	if err != nil {
		logrus.Errorf("load config: %v", err)
		return nil, err
	}

	return cfg, nil
}

func Mongo(cfg *mongodb.Config) (*mongo.Database, error) {
	mongoClient, err := mongodb.NewClient(cfg)
	if err != nil {
		logrus.Errorf("open mongodb connection: %v", err)
		return nil, err
	}

	return mongoClient.Database(cfg.Database), nil
}

func Click(cfg *click.Config) (*driver.Conn, error) {
	clickDB, err := click.NewClient(cfg)
	if err != nil {
		logrus.Fatalf("open click connection: %v", err)
		return nil, err
	}

	return clickDB, nil
}

func Repository(cfg *config.Config) (*repository.Repositories, error) {
	mdb, err := Mongo(cfg.MongoConfig)
	if err != nil {
		return nil, err
	}

	cdb, err := Click(cfg.ClickConfig)
	if err != nil {
		return nil, err
	}

	return repository.NewRepository(mdb, cdb), nil
}
