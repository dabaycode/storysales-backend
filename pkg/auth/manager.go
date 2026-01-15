package auth

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

const ExpiredError = "Token is expired"

type TokenManager interface {
	NewJWT(userID, userRole string) (string, error)
	ParseToken(accessToken, claimKey string, checkExpired bool) (string, error)
	NewRefreshToken() (string, error)
	GetRefreshTokenTTL() time.Duration
}

type Manager struct {
	signingKey      string
	authTokenTTL    time.Duration
	refreshTokenTTL time.Duration
}

func NewManager(config *config.AuthConfig) (*Manager, error) {
	if config.SigningKey == "" {
		return nil, errors.New("empty signing key")
	}

	return &Manager{
		signingKey:      config.SigningKey,
		authTokenTTL:    config.AuthTokenTTL,
		refreshTokenTTL: config.RefreshTokenTTL,
	}, nil
}

func (m *Manager) NewJWT(userID, userRole string) (string, error) {
	if len(userID) == 0 {
		return "", errors.New("userId cannot be empty")
	}

	if len(userRole) == 0 {
		userRole = string(model.UserRoleMember)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp":      time.Now().Add(m.authTokenTTL).Unix(),
		"userID":   userID,
		"userRole": userRole,
	})

	return token.SignedString([]byte(m.signingKey))
}

func (m *Manager) ParseToken(accessToken, claimKey string, checkExpired bool) (string, error) {
	if len(accessToken) == 0 {
		return "", errors.New("accessToken cannot be empty")
	}

	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (i interface{}, err error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.signingKey), nil
	})

	if err != nil {
		if err.Error() != ExpiredError || checkExpired {
			return "", err
		} else {
			err = nil
		}
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("error get user claims from token")
	}

	if err != nil {
		return "", err
	}

	return claims[claimKey].(string), nil
}

func (m *Manager) NewRefreshToken() (string, error) {
	b := make([]byte, 32)

	s := rand.NewSource(time.Now().Unix())
	r := rand.New(s)

	_, err := r.Read(b)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", b), nil
}

func (m *Manager) GetRefreshTokenTTL() time.Duration {
	return m.refreshTokenTTL
}
