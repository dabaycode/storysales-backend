package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/service"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	userID primitive.ObjectID
	notify bool
)

func main() {
	err := readArgs()
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}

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

	control := service.NewUsageControlService(
		cfg,
		r.ReactionsStatistic,
		r.Users,
		r.Groups,
		r.Stories,
	)

	updated, err := control.DeactivateStories(ctx, userID)
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}
	if updated > 0 && notify {
		err = control.NotifyBlockedUser(ctx, userID)
		if err != nil {
			logrus.Errorf("Failed to send notification: %s", err)
		}
	}
}

func readArgs() error {
	args := os.Args
	var hasUser bool = false
	var err error
	if len(args) > 0 {
		index := 1
		for index < len(args) {
			arg := args[index]
			switch arg {
			case "-h", "--help":
				printUsage()
				os.Exit(0)
				return nil
			case "-u", "--user":
				if len(args) <= index+1 {
					return fmt.Errorf("user id is not provided")
				}
				index++
				userID, err = primitive.ObjectIDFromHex(args[index])
				if err != nil {
					return fmt.Errorf("user id is not valid: %s", err)
				}
				hasUser = true
			case "-n", "--notify":
				notify = true
			}

			index++
		}
	}
	if !hasUser {
		return fmt.Errorf("user id is not provided")
	}
	return nil
}

func printUsage() {
	lines := []string{
		"Usage:",
		"deactivate_stories [-h|--help] [-u|--user] <user_id> [-n|--notify]",
		"Options:",
		"[-h|--help] - print usage",
		"[-u|--user] <user_id> - user ID",
		"[-n|--notify] - send notification to user",
	}
	fmt.Println(strings.Join(lines, "\n"))
}
