package mongodb

import (
	"context"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readconcern"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

func NewClient(cfg *Config) (*mongo.Client, error) {
	opts := options.Client().
		SetHosts(cfg.Addrs).
		SetSocketTimeout(cfg.Timeout).
		SetMaxPoolSize(cfg.PoolLimit).
		SetReadConcern(readconcern.Majority()).
		SetWriteConcern(writeconcern.New(
			writeconcern.WMajority(),
			writeconcern.WTimeout(cfg.WTimeout),
			writeconcern.J(true),
		))

	opts.SetAuth(
		options.Credential{
			AuthMechanism: cfg.Auth.Mechanism,
			AuthSource:    cfg.AuthDatabase,
			Username:      cfg.Auth.User,
			Password:      cfg.Auth.Password,
			PasswordSet:   true,
		},
	)

	client, err := mongo.NewClient(opts)
	if err != nil {
		logrus.Errorf("failed to initialize client: %s", err.Error())
		return nil, err
	}

	dialTimeout := 5 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	if err = client.Connect(ctx); err != nil {
		logrus.Errorf("failed to initialize client connect: %s", err.Error())
		return nil, err
	}

	if err = checkConnection(ctx, client); err != nil {
		logrus.Errorf("failed to initialize client checkConnection: %s", err.Error())
		return nil, err
	}

	return client, nil
}

func checkConnection(ctx context.Context, client *mongo.Client) error {
	rp, err := readpref.New(readpref.PrimaryMode)
	if err != nil {
		return err
	}

	return client.Ping(ctx, rp)
}
