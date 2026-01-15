package v1

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	authorizationHeader   = "Authorization"
	localeHeader          = "Accept-Language"
	userCtx               = "sub"
	cookieRefreshTokenKey = "REFRESH_TOKEN"
	ok                    = "ok"
)

var (
	userID primitive.ObjectID
)

func (h *Handler) bearerIdentity(c *gin.Context) {
	if err := h.checkToken(c, true); err != nil {
		renderError(c, http.StatusUnauthorized, err.Error())
		return
	}
}

func (h *Handler) bearerIdentityAdmin(c *gin.Context) {
	bearerToken := strings.Split(c.GetHeader(authorizationHeader), " ")[1]

	if len(bearerToken) == 0 {
		renderError(c, http.StatusUnauthorized, "Bearer token is empty")
		return
	}

	userRole, err := h.tokenManager.ParseToken(bearerToken, "userRole", true)
	if err != nil {
		renderError(c, http.StatusUnauthorized, err.Error())
		return
	}

	if userRole != string(model.UserRoleAdmin) {
		renderError(c, http.StatusUnauthorized, "Not enough rights ")
		return
	}
}

func (h *Handler) bearerIdentityWithoutExpired(c *gin.Context) {
	if err := h.checkToken(c, false); err != nil {
		renderError(c, http.StatusUnauthorized, err.Error())
		return
	}
}

func (h *Handler) checkToken(c *gin.Context, checkExpired bool) error {
	authorizationSplitHeader := strings.Split(c.GetHeader(authorizationHeader), " ")

	if len(authorizationSplitHeader) != 2 {
		return fmt.Errorf("Bearer token is empty")
	}

	bearerToken := authorizationSplitHeader[1]

	if len(bearerToken) == 36 {
		user, err := h.authService.FindUserByRefreshToken(c, bearerToken)
		if err != nil {
			return err
		}
		c.Set(userCtx, user.ID.Hex())
	} else {
		stringUserID, err := h.tokenManager.ParseToken(bearerToken, "userID", checkExpired)
		if err != nil {
			return err
		}

		c.Set(userCtx, stringUserID)
	}

	return nil
}

func (h *Handler) getUserID(c *gin.Context) (primitive.ObjectID, error) {
	id, exist := c.Get(userCtx)
	if !exist {
		err := errors.New("user id not found")
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	objectID, err := primitive.ObjectIDFromHex(id.(string))
	if err != nil {
		err = errors.New("user id is of invalid type")
		logrus.Error(err)
		return primitive.ObjectID{}, err
	}

	userID = objectID

	return objectID, nil
}

func (h *Handler) setRefreshToken(c *gin.Context, authToken *model.AuthTokenResponse) {
	c.SetCookie(
		cookieRefreshTokenKey,
		authToken.RefreshToken,
		authToken.ExpirationTime.Second(),
		"/api/v1/auth/refresh",
		"."+h.HTTPConfig.Domain,
		true,
		true,
	)
}

func getRefreshToken(c *gin.Context) (string, error) {
	var params model.AuthTokenRefreshInput
	err := c.BindJSON(&params)
	if err != nil {
		logrus.Error(err)
	}

	if len(params.RefreshToken) > 0 {
		return params.RefreshToken, nil
	}

	return c.Cookie(cookieRefreshTokenKey)
}

func (h *Handler) parsingDate(c *gin.Context) (string, string) {
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	if len(dateFrom) > 0 {
		dateFrom = strings.Replace(dateFrom, " ", "+", 1)
	}

	if len(dateTo) > 0 {
		dateTo = strings.Replace(dateTo, " ", "+", 1)
	}

	return dateFrom, dateTo
}

func (h *Handler) currentLocale(c *gin.Context) string {
	locale := c.GetHeader(localeHeader)

	if locale == "" {
		return "en"
	}

	return locale
}
