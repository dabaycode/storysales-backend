package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
)

func TestNewManager(t *testing.T) {
	var (
		signingKey = "123456"

		testTableNewManager = []struct {
			config   *config.AuthConfig
			expected interface{}
		}{
			{
				config:   &config.AuthConfig{},
				expected: "empty signing key",
			},
			{
				config:   &config.AuthConfig{SigningKey: signingKey},
				expected: &Manager{signingKey: signingKey},
			},
		}
	)

	for _, testCase := range testTableNewManager {
		manager, err := NewManager(testCase.config)

		if err != nil {
			assert.Equal(t, testCase.expected, err.Error(), testCase)
			continue
		}

		assert.Equal(t, testCase.expected, manager, testCase)
	}
}

func TestNewJWT(t *testing.T) {
	manager, err := NewManager(&config.AuthConfig{SigningKey: "1234", AuthTokenTTL: 1 * time.Hour, RefreshTokenTTL: 30 * time.Hour})
	if err != nil {
		t.Fatalf("NewManager error: %s", err.Error())
	}

	testTable := []struct {
		userID   string
		expected bool
	}{
		{
			userID:   "1234",
			expected: true,
		},
		{
			userID:   "sdfsdf23rtgdh3",
			expected: true,
		},
		{
			userID:   "",
			expected: false,
		},
	}

	for _, testCase := range testTable {
		_, err := manager.NewJWT(testCase.userID, "")

		if err == nil && testCase.expected {
			assert.Nil(t, err, testCase)
		} else {
			assert.NotNil(t, err, testCase)
		}
	}
}

func TestParseToken(t *testing.T) {
	userID := "123456"

	expiredManager, err := NewManager(&config.AuthConfig{SigningKey: "1234", AuthTokenTTL: 0, RefreshTokenTTL: 30 * time.Hour})
	if err != nil {
		t.Fatalf("NewManager error: %s", err.Error())
	}
	expiredToken, err := expiredManager.NewJWT(userID, "")
	if err != nil {
		t.Fatalf("NewManager error: %s", err.Error())
	}

	manager, err := NewManager(&config.AuthConfig{SigningKey: "1234", AuthTokenTTL: 1 * time.Hour, RefreshTokenTTL: 30 * time.Hour})
	if err != nil {
		t.Fatalf("NewManager error: %s", err.Error())
	}

	token, err := manager.NewJWT(userID, "")
	if err != nil {
		t.Fatalf("newJWT error: %s", err.Error())
	}

	splitToken := strings.Split(token, ".")
	HS384Token := strings.Join([]string{"eyJhbGciOiJIUzM4NCIsInR5cCI6IkpXVCJ9", splitToken[1], splitToken[2]}, ".")

	testTable := []struct {
		accessToken      string
		expected         string
		dontCheckExpired bool
	}{
		{
			accessToken: token,
			expected:    userID,
		},
		{
			accessToken: userID,
			expected:    "token contains an invalid number of segments",
		},
		{
			accessToken: token + " ",
			expected:    "illegal base64 data at input byte 43",
		},
		{
			accessToken: "Bearer" + token,
			expected:    "invalid character '\\x05' looking for beginning of value",
		},
		{
			accessToken: HS384Token,
			expected:    "signature is invalid",
		},
		{
			accessToken: expiredToken,
			expected:    "Token is expired",
		},
		{
			accessToken:      expiredToken,
			expected:         userID,
			dontCheckExpired: true,
		},
		{
			accessToken: "",
			expected:    "accessToken cannot be empty",
		},
	}

	for _, testCase := range testTable {
		if testCase.accessToken == expiredToken {
			time.Sleep(1 * time.Second)
		}

		pt, err := manager.ParseToken(testCase.accessToken, "userID", !testCase.dontCheckExpired)
		if err != nil {
			assert.Equal(t, testCase.expected, err.Error(), testCase)
		} else {
			assert.Equal(t, testCase.expected, pt, testCase)
		}
	}
}

func TestNewRefreshToken(t *testing.T) {
	manager, err := NewManager(&config.AuthConfig{SigningKey: "1234", AuthTokenTTL: 1 * time.Hour, RefreshTokenTTL: 30 * time.Hour})
	if err != nil {
		t.Fatalf("NewManager error: %s", err.Error())
	}

	for i := 0; i < 10; i++ {
		rt, err := manager.NewRefreshToken()
		assert.NotNil(t, rt, rt)
		assert.Nil(t, err, err)
	}
}

func TestGetRefreshTokenTTL(t *testing.T) {
	refreshTokenTTL := 30 * time.Hour
	manager, err := NewManager(&config.AuthConfig{
		SigningKey:      "1234",
		AuthTokenTTL:    1 * time.Hour,
		RefreshTokenTTL: refreshTokenTTL,
	})
	if err != nil {
		t.Fatalf("NewManager error: %s", err.Error())
	}

	testTable := []struct {
		expected time.Duration
	}{
		{
			expected: refreshTokenTTL,
		},
		{
			expected: 1 * time.Second,
		},
	}

	for _, testCase := range testTable {
		if testCase.expected == refreshTokenTTL {
			assert.Equal(t, testCase.expected, manager.GetRefreshTokenTTL(), testCase)
		} else {
			assert.NotEqual(t, testCase.expected, manager.GetRefreshTokenTTL(), testCase)
		}
	}
}
