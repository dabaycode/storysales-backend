package onesignal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"net/http"
	"time"
)

type Notification map[string]interface{}
type NotificationCustomData map[string]interface{}

type Client struct {
	appID  string
	appKey string
}

func NewClient(cfg *Config) *Client {
	return &Client{
		appID:  cfg.AppID,
		appKey: cfg.AppKey,
	}
}

func (c *Client) SendNotification(ctx context.Context, notification Notification) error {
	notification["app_id"] = c.appID

	client := &http.Client{
		Timeout: time.Second * 10,
	}

	body, err := json.Marshal(notification)
	if err != nil {
		logrus.Error(err)
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://onesignal.com/api/v1/notifications",
		bytes.NewBuffer(body),
	)
	if err != nil {
		logrus.Error(err)
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.appKey))

	response, err := client.Do(req)
	defer response.Body.Close()

	if err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}
