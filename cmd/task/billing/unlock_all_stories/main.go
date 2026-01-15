package main

import (
	"context"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
)

func main() {
	cfg, err := prepare.Config()
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}

	r, err := prepare.Repository(cfg)
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	updated, err := r.Stories.ActivateAllStories(ctx)
	if err != nil {
		logrus.Fatalf("failed to activate stories: %s", err)
	}
	logrus.Infof("Activated %d stories", updated)

	// Reset MAU

	err = r.Users.GlobalMauReset(ctx)
	if err != nil {
		logrus.Fatalf("failed to reset MAU: %s", err)
	}
}
