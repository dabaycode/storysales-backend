package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type GoogleClient struct {
	googleConfig oauth2.Config
}

type UserInfo struct {
	Id            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

func NewGoogleClient(cfg *Config) *GoogleClient {
	oauthConfig := &oauth2.Config{
		ClientID:     cfg.Google.ClientID,
		ClientSecret: cfg.Google.SecretID,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		RedirectURL:  cfg.Google.RedirectURL,
		Endpoint:     google.Endpoint,
	}

	return &GoogleClient{*oauthConfig}
}

func (c *GoogleClient) AuthURL(state string) string {
	return c.googleConfig.AuthCodeURL(state)
}

func (c *GoogleClient) GetToken(ctx context.Context, code string) (*oauth2.Token, error) {
	return c.googleConfig.Exchange(ctx, code)
}

func (c *GoogleClient) TokenInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	url := fmt.Sprintf("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + accessToken)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req = req.WithContext(ctx)

	client := http.DefaultClient
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var userData UserInfo
	err = json.Unmarshal(body, &userData)
	if err != nil {
		return nil, err
	}

	fmt.Println(userData.Name)

	return &userData, nil
}
