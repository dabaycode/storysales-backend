package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/service"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	fromDate time.Time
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

	usersToUpdate, err := r.ReactionsStatistic.MonthlyActiveUsersReport(ctx, fromDate, time.Now())
	if err != nil {
		logrus.Fatalf("failed to get report: %s", err)
	}

	for _, row := range usersToUpdate {
		checkUser(ctx, row, control, r.Users)
	}
}

func checkUser(ctx context.Context, report model.AnalyticsReportItem, control service.UsageControl, users repository.Users) {
	logrus.Infof("Update Owner ID: %s, Count: %d", report.Value, report.Total)
	mau := report.Total
	userID, err := primitive.ObjectIDFromHex(report.Value)
	if err != nil {
		logrus.Errorf("Failed to process user: %s", err)
		return
	}
	limit, err := control.GetUserMauLimit(ctx, userID)
	if err != nil {
		logrus.Errorf("Failed to get user MAU limit: %s", err)
		return
	}

	user, err := users.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Errorf("Failed to get user: %s", err)
		return
	}

	user.MauUsage = mau

	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": bson.M{"mau_usage": mau}}
	err = users.UpdateUser(ctx, &filter, &update)
	if err != nil {
		logrus.Errorf("Failed to update user MAU: %s", err)
		return
	}
	if limit == 0 {
		return
	}

	threshold := min(limit/10, 1000)

	startOfTheMonth := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
	if user.MauNotificationDate.Before(startOfTheMonth) {
		user.MauNotificationStage = model.UserMauNotificationStageNone
	}

	if mau <= limit && user.MauNotificationStage < model.UserMauNotificationStageWarning && mau >= limit-threshold {
		err = control.SendMauWarning(ctx, userID, mau, limit)
		if err != nil {
			logrus.Errorf("Failed to send MAU warning: %s", err)
		}
	}

	if limit > mau {
		return
	}

	if user.MauNotificationStage < model.UserMauNotificationStageAlert {
		err = control.SendMauAlert(ctx, userID, mau, limit)
		if err != nil {
			logrus.Errorf("Failed to send MAU alert: %s", err)
		}
		return
	}

	if user.MauNotificationDate.AddDate(0, 0, 3).After(time.Now()) {
		return
	}

	logrus.Infof("Block stories of User ID: %s, MAU: %d, Limit: %d", user.ID.Hex(), user.MauUsage, limit)

	updated, err := control.DeactivateStories(ctx, userID)
	if err != nil {
		logrus.Errorf("Failed to block user stories: %s", err)
	}
	if updated == 0 {
		return
	}
	err = control.NotifyBlockedUser(ctx, userID)
	if err != nil {
		logrus.Errorf("Failed to notify user: %s", err)
	}
}

func readArgs() error {
	args := os.Args
	var hasDuration bool = false
	if len(args) > 0 {
		index := 1
		for index < len(args) {
			arg := args[index]
			switch arg {
			case "-h", "--help":
				printUsage()
				os.Exit(0)
				return nil
			case "-d", "--duration":
				if len(args) <= index+1 {
					return fmt.Errorf("duration is not provided")
				}
				index++
				duration, err := time.ParseDuration(args[index])
				if err != nil {
					return fmt.Errorf("duration is not valid: %s", err)
				}

				fromDate = time.Now().Add(-duration)
				hasDuration = true
			}

			index++
		}
	}
	if !hasDuration {
		return fmt.Errorf("duration is not provided")
	}
	return nil
}

func printUsage() {
	lines := []string{
		"Usage:",
		"billing_mau_limit [-d|--duration] <duration>",
		"Options:",
		"[-h|--help] - print this message",
		"[-d|--duration] <duration> - duration of the period to get owner IDs",
	}
	fmt.Println(strings.Join(lines, "\n"))
}
