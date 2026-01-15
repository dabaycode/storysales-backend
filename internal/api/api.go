package api

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/delivery/http"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/server"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/service"
	"gitlab.com/softeamapps/storysdk-backend/pkg/ability"
	"gitlab.com/softeamapps/storysdk-backend/pkg/auth"
	"gitlab.com/softeamapps/storysdk-backend/pkg/database/click"
	"gitlab.com/softeamapps/storysdk-backend/pkg/database/mongodb"
	"gitlab.com/softeamapps/storysdk-backend/pkg/hash"
	"gitlab.com/softeamapps/storysdk-backend/pkg/oauth"
	"gitlab.com/softeamapps/storysdk-backend/pkg/onesignal"
	"gitlab.com/softeamapps/storysdk-backend/pkg/uploader"
)

// Run initializes whole application

func Run() {
	logrus.SetReportCaller(true)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	cfg := initConfig()

	hasher, err := hash.NewHasher(cfg.HasherConfig.Salt)
	if err != nil {
		logrus.Fatalf("error New Hasher: %s", err.Error())
		return
	}

	oneSignal := onesignal.NewClient(cfg.OneSignalConfig)
	tokenManager, err := auth.NewManager(cfg.AuthConfig)
	if err != nil {
		logrus.Fatalf("error Auth Manager: %s", err.Error())
		return
	}

	mongoClient, err := mongodb.NewClient(cfg.MongoConfig)
	if err != nil {
		logrus.Fatalf("open mongodb connection: %v", err)
	}
	mdb := mongoClient.Database(cfg.MongoConfig.Database)

	cdb, err := click.NewClient(cfg.ClickConfig)
	if err != nil {
		logrus.Fatalf("open click connection: %v", err)
	}

	s3, err := uploader.NewClient(cfg.S3Config)
	if err != nil {
		logrus.Fatalf("open s3 connection: %v", err)
	}

	ablt := ability.NewAbility(mdb)

	googleOAuth := oauth.NewGoogleClient(cfg.OAuthConfig)
	microsoftOAuth := oauth.NewMicrosoftClient(cfg.OAuthConfig)

	repositories := repository.NewRepository(mdb, cdb)
	services := service.NewService(repositories, googleOAuth, microsoftOAuth, tokenManager, hasher, oneSignal, s3, ablt, cfg)
	handlers := http.NewHandler(services, tokenManager, cfg.HTTPConfig)

	handler, err := handlers.Init(
		cfg.AppConfig.GinMode,
		cfg.NewRelicConfig.AppName,
		cfg.NewRelicConfig.ApiKey,
	)
	if err != nil {
		logrus.Fatal(err.Error())
		return
	}

	srv := server.NewServer(cfg.HTTPConfig, handler)
	go func() {
		if err = srv.Run(); err != nil {
			logrus.Fatalf("error occurred while running http server: %s\n", err.Error())
		}
	}()

	logrus.Info("Server started")

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	<-quit

	if err = mongoClient.Disconnect(context.Background()); err != nil {
		logrus.Fatal(err.Error())
	}
}

func initConfig() *config.Config {
	err := godotenv.Load()
	if err != nil {
		logrus.Errorf("Error loading .env file: %v", err)
	}

	cfg := config.NewDefaultConfig()
	err = env.Parse(cfg)
	if err != nil {
		logrus.Fatalf("load config: %v", err)
	}

	return cfg
}
