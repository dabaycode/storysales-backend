package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/pkg/oauth"

	"github.com/sirupsen/logrus"
	"github.com/thanhpk/randstr"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/auth"
	"gitlab.com/softeamapps/storysdk-backend/pkg/hash"
	"gitlab.com/softeamapps/storysdk-backend/pkg/onesignal"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuthService struct {
	userRepo          repository.Users
	authTokenRepo     repository.AuthTokens
	timeCodeRepo      repository.TimeCodes
	collaborationRepo repository.Collaborations
	googleOAuth       *oauth.GoogleClient
	microsoftOAuth    *oauth.MicrosoftClient
	tokenManager      *auth.Manager
	hasher            *hash.Manager
	oneSignal         *onesignal.Client
	httpCfg           *config.HTTPConfig
}

func NewAuthService(
	userRepo repository.Users,
	authTokenRepo repository.AuthTokens,
	timeCodeRepo repository.TimeCodes,
	collaborationRepo repository.Collaborations,
	googleOAuth *oauth.GoogleClient,
	microsoftOAuth *oauth.MicrosoftClient,
	tokenManager *auth.Manager,
	hasher *hash.Manager,
	oneSignal *onesignal.Client,
	httpCfg *config.HTTPConfig,
) *AuthService {
	return &AuthService{
		userRepo:          userRepo,
		authTokenRepo:     authTokenRepo,
		timeCodeRepo:      timeCodeRepo,
		collaborationRepo: collaborationRepo,
		googleOAuth:       googleOAuth,
		microsoftOAuth:    microsoftOAuth,
		tokenManager:      tokenManager,
		hasher:            hasher,
		oneSignal:         oneSignal,
		httpCfg:           httpCfg,
	}
}

func (s *AuthService) SignUp(ctx context.Context, input model.UserSignUpInput) (*model.AuthTokenResponse, error) {
	if input.Password != input.PasswordConfirmation {
		err := errors.New("password are not matching")
		logrus.Error(err)
		return nil, err
	}

	input.Email = strings.ToLower(input.Email)

	currentTime := time.Now()
	hashedPassword, err := s.hasher.Hash(input.Password)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	user := model.User{
		Email:     input.Email,
		FullName:  input.FullName,
		Password:  hashedPassword,
		Role:      model.UserRoleMember,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Confirm:   false,
	}

	userID, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	err = s.collaborationRepo.CollaborationUpdateCollaboratorID(ctx, user.Email, userID)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	authTokenResponse, err := s.generateTokens(userID.Hex(), string(user.Role), "")
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if err = s.createAuthToken(ctx, userID, authTokenResponse); err != nil {
		return nil, err
	}

	code, err := s.getTimeCode(ctx, userID)
	if err != nil {
		return nil, err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateConfirmEmail,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"code":   code,
			"year":   time.Now().Year(),
			"domain": s.httpCfg.Domain,
		},
	}

	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
	}

	return authTokenResponse, err
}

func (s *AuthService) SignIn(ctx context.Context, input model.UserSignInInput, bearerToken string) (*model.AuthTokenResponse, error) {
	input.Email = strings.ToLower(input.Email)

	hashedPassword, err := s.hasher.Hash(input.Password)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	input.Password = hashedPassword
	user, err := s.userRepo.FindUserByEmailAndPassword(ctx, input)
	if err != nil {
		return nil, err
	}

	authTokenResponse, err := s.generateTokens(user.ID.Hex(), string(user.Role), bearerToken)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if err = s.createAuthToken(ctx, user.ID, authTokenResponse); err != nil {
		return nil, err
	}

	return authTokenResponse, err
}

func (s *AuthService) UpdateRefreshToken(ctx context.Context, input model.AuthTokenRefreshAndUserInput) (*model.AuthTokenResponse, error) {
	token, err := s.authTokenRepo.FindAuthToken(ctx, input)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	user, err := s.userRepo.UserFindByID(ctx, token.UserID)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	authTokenResponse, err := s.generateTokens(token.UserID.Hex(), string(user.Role), "")
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	currentTime := time.Now()
	token.UpdatedAt = currentTime
	token.RefreshToken = authTokenResponse.RefreshToken
	token.ExpirationTime = authTokenResponse.ExpirationTime

	if err = s.authTokenRepo.UpdateAuthToken(ctx, token); err != nil {
		return nil, err
	}

	return authTokenResponse, nil
}

func (s *AuthService) Logout(ctx context.Context, input model.AuthTokenRefreshAndUserInput) error {
	_, err := s.authTokenRepo.FindAuthToken(ctx, input)
	if err != nil {
		return err
	}

	if err = s.authTokenRepo.DeleteAuthToken(ctx, input); err != nil {
		return err
	}

	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, input model.UserEmailInput) error {
	input.Email = strings.ToLower(input.Email)

	user, err := s.userRepo.FindUserByEmail(ctx, input.Email)
	if err != nil {
		return err
	}

	currentTime := time.Now()
	timeCode := model.TimeCode{
		UserID:         user.ID,
		Code:           randstr.String(8),
		Use:            false,
		Type:           model.TimeCodeTypePassword,
		ExpirationTime: currentTime.AddDate(0, 0, 1),
		CreatedAt:      currentTime,
		UpdatedAt:      currentTime,
	}
	_, err = s.timeCodeRepo.CreateTimeCode(ctx, timeCode)
	if err != nil {
		return err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateResetPassword,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"code":       timeCode.Code,
			"user_email": user.Email,
			"year":       time.Now().Year(),
			"domain":     s.httpCfg.Domain,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}

func (s *AuthService) NewPassword(ctx context.Context, input model.UserNewPasswordInput) (*model.AuthTokenResponse, error) {
	timeCode, err := s.timeCodeRepo.FindTimeCodeByCode(ctx, input.Code)
	if err != nil {
		return nil, err
	}

	if timeCode.Type != model.TimeCodeTypePassword {
		err = errors.New("time code type invalid")
		logrus.Error(err)
		return nil, err
	}

	if timeCode != nil && (timeCode.Use || time.Now().After(timeCode.ExpirationTime)) {
		err = errors.New("code already used")
		logrus.Error(err)
		return nil, err
	}

	timeCode, err = s.timeCodeRepo.UpdateTimeCodeByID(ctx, model.TimeCodeUseInput{
		ID: timeCode.ID, Use: false, Type: model.TimeCodeTypePassword,
	})
	if err != nil {
		return nil, err
	}

	hashedPassword, err := s.hasher.Hash(input.Password)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	userID, err := s.userRepo.UpdateUserPassword(ctx, model.UserPasswordInput{
		ID: timeCode.UserID, Password: hashedPassword,
	})
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err = s.authTokenRepo.UpdateExpirationTimeAllAuthToken(ctx, userID); err != nil {
		return nil, err
	}

	authTokenResponse, err := s.generateTokens(userID.Hex(), string(user.Role), "")
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if err = s.createAuthToken(ctx, userID, authTokenResponse); err != nil {
		return nil, err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplatePasswordChanged,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"year":   time.Now().Year(),
			"domain": s.httpCfg.Domain,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
		return nil, err
	}

	return authTokenResponse, err
}

func (s *AuthService) generateTokens(id, userRole, refreshToken string) (*model.AuthTokenResponse, error) {
	accessToken, err := s.tokenManager.NewJWT(id, userRole)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	// FIXME: only figma auth
	if len(refreshToken) != 36 {
		refreshToken, err = s.tokenManager.NewRefreshToken()
		if err != nil {
			logrus.Error(err)
			return nil, err
		}
	}

	return &model.AuthTokenResponse{
		AccessToken:    accessToken,
		RefreshToken:   refreshToken,
		ExpirationTime: time.Now().Add(s.tokenManager.GetRefreshTokenTTL()),
	}, nil
}

func (s *AuthService) createAuthToken(ctx context.Context, userID primitive.ObjectID, authTokenResponse *model.AuthTokenResponse) error {
	currentTime := time.Now()
	_, err := s.authTokenRepo.CreateAuthToken(ctx, model.AuthToken{
		RefreshToken:   authTokenResponse.RefreshToken,
		UserID:         userID,
		Fingerprint:    "fingerprint",
		ExpirationTime: authTokenResponse.ExpirationTime,
		CreatedAt:      currentTime,
		UpdatedAt:      currentTime,
	})
	if err != nil {
		logrus.Error(err)
	}

	return err
}

func (s *AuthService) FindUserByRefreshToken(ctx context.Context, refreshToken string) (*model.User, error) {
	token, err := s.authTokenRepo.FindAuthTokenByRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	return s.userRepo.UserFindByID(ctx, token.UserID)
}

func (s *AuthService) ConfirmEmail(ctx context.Context, code string) (*model.AuthTokenResponse, error) {
	timeCode, err := s.timeCodeRepo.FindTimeCodeByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	if timeCode.Type != model.TimeCodeTypeEmail {
		err = errors.New("time code type invalid")
		logrus.Error(err)
		return nil, err
	}

	if timeCode.Use || time.Now().After(timeCode.ExpirationTime) {
		err = errors.New("code already used")
		logrus.Error(err)
		return nil, err
	}

	timeCode, err = s.timeCodeRepo.UpdateTimeCodeByID(ctx, model.TimeCodeUseInput{ID: timeCode.ID, Use: true, Type: model.TimeCodeTypeEmail})
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.UserFindByID(ctx, timeCode.UserID)
	if err != nil {
		return nil, err
	}
	if user.Confirm {
		return nil, errors.New("email has been confirmed")
	}

	err = s.userRepo.UserConfirm(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	authTokenResponse, err := s.generateTokens(user.ID.Hex(), string(user.Role), "")
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if err = s.createAuthToken(ctx, user.ID, authTokenResponse); err != nil {
		return nil, err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateEmailConfirmed,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"year":   time.Now().Year(),
			"domain": s.httpCfg.Domain,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
		return nil, err
	}

	return authTokenResponse, nil
}

func (s *AuthService) SendConfirmEmail(ctx context.Context, userID primitive.ObjectID) error {
	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		return err
	}

	if user.Confirm {
		err = errors.New("email has been confirmed")
		logrus.Error(err)
		return err
	}

	code, err := s.getTimeCode(ctx, user.ID)
	if err != nil {
		return err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateConfirmEmail,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"code":   code,
			"year":   time.Now().Year(),
			"domain": s.httpCfg.Domain,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
	}
	return err
}

func (s *AuthService) ResendConfirmEmail(ctx context.Context, input *model.UserEmailInput) error {
	input.Email = strings.ToLower(input.Email)

	user, err := s.userRepo.FindUserByEmail(ctx, input.Email)
	if err != nil {
		return err
	}

	if user.Confirm {
		err = errors.New("email has been confirmed")
		logrus.Error(err)
		return err
	}

	code, err := s.getTimeCode(ctx, user.ID)
	if err != nil {
		return err
	}

	event := onesignal.Notification{
		"template_id":          onesignal.TemplateConfirmEmail,
		"include_email_tokens": []string{user.Email},
		"custom_data": onesignal.NotificationCustomData{
			"code":   code,
			"year":   time.Now().Year(),
			"domain": s.httpCfg.Domain,
		},
	}
	if err = s.oneSignal.SendNotification(ctx, event); err != nil {
		logrus.Error(err)
	}

	return err
}

func (s *AuthService) getTimeCode(ctx context.Context, userID primitive.ObjectID) (string, error) {
	timeCode, err := s.timeCodeRepo.FindTimeCodeByUser(ctx, userID)

	if timeCode != nil && timeCode.Use == false && time.Now().Before(timeCode.ExpirationTime) && timeCode.Type == model.TimeCodeTypeEmail {
		return timeCode.Code, err
	}

	currentTime := time.Now()
	code := randstr.String(8)

	timeCodeInput := model.TimeCode{
		UserID:         userID,
		Code:           code,
		Use:            false,
		Type:           model.TimeCodeTypeEmail,
		ExpirationTime: currentTime.AddDate(0, 1, 0),
		CreatedAt:      currentTime,
		UpdatedAt:      currentTime,
	}
	_, err = s.timeCodeRepo.CreateTimeCode(ctx, timeCodeInput)
	if err != nil {
		logrus.Error(err)
	}

	return code, err
}

func (s *AuthService) GoogleLogin(ctx context.Context, state string) string {
	return s.googleOAuth.AuthURL(state)
}

func (s *AuthService) MicrosoftLogin(ctx context.Context, state string) string {
	return s.microsoftOAuth.AuthURL(state)
}

func (s *AuthService) RandToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		glog.Fatalf("[Gin-OAuth] Failed to read rand: %v", err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func (s *AuthService) GoogleCallback(ctx context.Context, localState, googleState, googleCode string) (*model.AuthTokenResponse, error) {
	//if localState != googleState {
	//	return nil, fmt.Errorf("invalid state")
	//}

	token, err := s.googleOAuth.GetToken(ctx, googleCode)
	if err != nil {
		return nil, err
	}

	userInfo, _ := s.googleOAuth.TokenInfo(ctx, token.AccessToken)
	return s.singInOAuthUser(ctx, userInfo, googleState)
}

func (s *AuthService) MicrosoftCallback(ctx context.Context, localState, microsoftState, microsoftCode string) (*model.AuthTokenResponse, error) {
	token, err := s.microsoftOAuth.GetToken(ctx, microsoftCode)
	if err != nil {
		return nil, err
	}

	userInfo, _ := s.microsoftOAuth.TokenInfo(ctx, token.AccessToken)
	return s.singInOAuthUser(ctx, userInfo, microsoftState)
}

func (s *AuthService) singInOAuthUser(ctx context.Context, info *oauth.UserInfo, hash string) (*model.AuthTokenResponse, error) {
	info.Email = strings.ToLower(info.Email)
	var user model.User
	var err error
	user, err = s.userRepo.FindUserByEmail(ctx, info.Email)
	if err != nil {
		currentTime := time.Now()

		hashedPassword, err := s.hasher.Hash(hash)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}

		user = model.User{
			Email:     info.Email,
			FullName:  info.Name,
			Password:  hashedPassword,
			Role:      model.UserRoleMember,
			CreatedAt: currentTime,
			UpdatedAt: currentTime,
			Confirm:   true,
		}

		userID, err := s.userRepo.CreateUser(ctx, user)
		if err != nil {
			return nil, err
		}

		err = s.collaborationRepo.CollaborationUpdateCollaboratorID(ctx, user.Email, userID)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}
	}

	authTokenResponse, err := s.generateTokens(user.ID.Hex(), string(user.Role), "")
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	if err = s.createAuthToken(ctx, user.ID, authTokenResponse); err != nil {
		return nil, err
	}

	return authTokenResponse, err
}
