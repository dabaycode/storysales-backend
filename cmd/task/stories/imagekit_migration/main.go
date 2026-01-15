package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/cmd/task/prepare"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	entityID   *primitive.ObjectID
	collection string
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

	s3URL := "https://storysdk.s3.eu-north-1.amazonaws.com"
	imgixURL := "https://storysdk.imgix.net"
	cloudfrontURL := "https://d1si975cjir3p3.cloudfront.net"
	from := []string{s3URL, imgixURL, cloudfrontURL}

	var imageKitURL string
	if cfg.S3Config.ImageKit.AppID != "" {
		imageKitURL = fmt.Sprintf("https://ik.imagekit.io/%s", cfg.S3Config.ImageKit.AppID)
	} else {
		logrus.Fatalf("ImageKit AppID is missing")
	}

	db, err := prepare.Mongo(cfg.MongoConfig)
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if collection == mongodb.CollectionStoryData {
		migrateStories(ctx, db, from, imageKitURL)
	} else if collection == mongodb.CollectionGroups {
		migrageGroups(ctx, db, from, imageKitURL)
	} else {
		logrus.Fatalf("Invalid collection: %s", collection)
	}
}

func migrateStories(ctx context.Context, db *mongo.Database, from []string, imageKitURL string) {
	storyDataCollection := db.Collection(mongodb.CollectionStoryData)
	cursor, err := storyDataCollection.Find(ctx, makeFilter())
	if err != nil {
		logrus.Fatalf("Failed to fetch stories: %v", err)
	}
	defer cursor.Close(ctx)

	var storyData []model.StoryData
	if err = cursor.All(ctx, &storyData); err != nil {
		logrus.Fatalf("Failed to fetch story data: %v", err)
	}

	for _, data := range storyData {
		updateRequired := false

		// Replace URLs in Background
		newBackground, changed := replaceURLs(data.Background, from, imageKitURL)
		if changed {
			data.Background = newBackground
			updateRequired = true
		}

		// Replace URLs in Widgets
		for i, widget := range data.Widgets {
			newWidget, changed := replaceURLs(widget, from, imageKitURL)
			if changed {
				data.Widgets[i] = newWidget
				updateRequired = true
			}
		}

		// Replace URLs in History.StoryData.Background
		if data.History != nil && data.History.StoryData != nil {
			newHistoryBackground, changed := replaceURLs(data.History.StoryData.Background, from, imageKitURL)
			if changed {
				data.History.StoryData.Background = newHistoryBackground
				updateRequired = true
			}

			// Replace URLs in History.StoryData.Widgets
			for i, widget := range data.History.StoryData.Widgets {
				newWidget, changed := replaceURLs(widget, from, imageKitURL)
				if changed {
					data.History.StoryData.Widgets[i] = newWidget
					updateRequired = true
				}
			}
		}

		// Update the document in the database if any changes were made
		if updateRequired {
			_, err := storyDataCollection.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data})
			if err != nil {
				logrus.Errorf("Failed to update story data for story_id %s: %v", data.ID.Hex(), err)
			}
		}
	}
}

func migrageGroups(ctx context.Context, db *mongo.Database, from []string, imageKitURL string) {
	groupsCollection := db.Collection(mongodb.CollectionGroups)
	cursor, err := groupsCollection.Find(ctx, makeFilter())
	if err != nil {
		logrus.Fatalf("Failed to fetch groups: %v", err)
	}
	defer cursor.Close(ctx)

	var groups []model.Group
	if err = cursor.All(ctx, &groups); err != nil {
		logrus.Fatalf("Failed to fetch groups: %v", err)
	}

	for _, group := range groups {
		updateRequired := false
		group.ImageURL, updateRequired = replaceURLsInDict(group.ImageURL, from, imageKitURL)

		// Update the document in the database if any changes were made
		if updateRequired {
			_, err := groupsCollection.UpdateOne(ctx, bson.M{"_id": group.ID}, bson.M{"$set": group})
			if err != nil {
				logrus.Errorf("Failed to update group data for group_id %s: %v", group.ID.Hex(), err)
			}
		}
	}
}

func replaceURLsInDict(dict map[string]string, from []string, to string) (map[string]string, bool) {
	changed := false
	for key, value := range dict {
		for _, prefix := range from {
			if strings.HasPrefix(value, prefix) {
				changed = true
				result := strings.Replace(value, prefix, to, -1)
				fmt.Printf("Replacing %s with %s -> %s\n", prefix, to, result)
				dict[key] = result
			}
		}
	}
	return dict, changed
}

func replaceURLs(raw json.RawMessage, from []string, to string) (json.RawMessage, bool) {
	var content interface{}
	if err := json.Unmarshal(raw, &content); err != nil {
		return raw, false
	}

	changed := false

	var replace func(value interface{}) interface{}
	replace = func(value interface{}) interface{} {
		switch v := value.(type) {
		case string:
			for _, prefix := range from {
				if strings.HasPrefix(v, prefix) {
					changed = true
					result := strings.Replace(v, prefix, to, -1)
					fmt.Printf("Replacing %s with %s -> %s\n", prefix, to, result)
					return result
				}
			}
			if !changed && strings.HasPrefix(v, "http") {
				fmt.Printf("Skipping %s\n", v)
			}
		case map[string]interface{}:
			for key, val := range v {
				v[key] = replace(val)
			}
		case []interface{}:
			for i, val := range v {
				v[i] = replace(val)
			}
		}
		return value
	}

	content = replace(content)
	if changed {
		newRaw, _ := json.Marshal(content)
		return newRaw, true
	}
	return raw, false
}

func readArgs() error {
	args := os.Args
	if len(args) > 0 {
		index := 1
		for index < len(args) {
			arg := args[index]
			switch arg {
			case "-h", "--help":
				printUsage()
				os.Exit(0)
				return nil
			case "-id":
				if len(args) <= index+1 {
					return fmt.Errorf("story id is not provided")
				}
				index++
				id, err := primitive.ObjectIDFromHex(args[index])
				if err != nil {
					return fmt.Errorf("story id is not valid: %s", err)
				}
				entityID = &id
			case "-e", "--entity":
				if len(args) <= index+1 {
					return fmt.Errorf("entity is not provided")
				}
				index++
				entity := args[index]
				switch entity {
				case "stories":
					collection = mongodb.CollectionStoryData
				case "groups":
					collection = mongodb.CollectionGroups
				default:
					return fmt.Errorf("entity must be 'stories' or 'groups'")
				}
			}

			index++
		}
	}
	return nil
}

func makeFilter() bson.M {
	filter := bson.M{}
	if entityID != nil {
		filter["_id"] = entityID
	}
	return filter
}

func printUsage() {
	lines := []string{
		"Usage:",
		"imagekit_migration [-h|--help] [-e|--entity] <entity> [-id] <entity_id>",
		"Options:",
		"[-h|--help] - print usage",
		"[-id] <entity_id> - Migrate URL by ID",
		"[-e|--entity] <entity> - Migrate all stories or groups",
	}
	fmt.Println(strings.Join(lines, "\n"))
}
