package oauth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/microsoft"
)

type MicrosoftClient struct {
	microsoftConfig oauth2.Config
}

type MicrosoftUserInfo struct {
	Id         string `json:"id"`
	Email      string `json:"mail"`
	Name       string `json:"displayName"`
	GivenName  string `json:"givenName"`
	FamilyName string `json:"surname"`
	Locale     string `json:"preferredLanguage"`
}

func NewMicrosoftClient(cfg *Config) *MicrosoftClient {
	oauthConfig := &oauth2.Config{
		ClientID:     cfg.Microsoft.ClientID,
		ClientSecret: cfg.Microsoft.SecretID,
		Scopes:       []string{"User.Read", "openid", "email", "profile"},
		RedirectURL:  cfg.Microsoft.RedirectURL,
		Endpoint:     microsoft.AzureADEndpoint("common"),
	}
	return &MicrosoftClient{microsoftConfig: *oauthConfig}
}

func (c *MicrosoftClient) AuthURL(state string) string {
	return c.microsoftConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "select_account"))
}

func (c *MicrosoftClient) GetToken(ctx context.Context, code string) (*oauth2.Token, error) {
	return c.microsoftConfig.Exchange(ctx, code)
}

func (c *MicrosoftClient) TokenInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	url := "https://graph.microsoft.com/v1.0/me"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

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

	var msUserInfo MicrosoftUserInfo
	err = json.Unmarshal(body, &msUserInfo)
	if err != nil {
		return nil, err
	}

	userInfo := &UserInfo{
		Id:         msUserInfo.Id,
		Email:      msUserInfo.Email,
		Name:       msUserInfo.Name,
		GivenName:  msUserInfo.GivenName,
		FamilyName: msUserInfo.FamilyName,
		Locale:     msUserInfo.Locale,
	}

	return userInfo, nil
}
