package v1

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

const stateKey = "state"

func (h *Handler) authRoutesInit(api *gin.RouterGroup) {
	auth := api.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
		auth.GET("/confirm-email/:code", h.confirmEmail)
		auth.POST("/resend-confirm-email", h.resendConfirmEmail)
		auth.POST("/refresh", h.bearerIdentityWithoutExpired, h.refresh)
		auth.POST("/logout", h.bearerIdentity, h.logout)
		auth.POST("/reset-password", h.resetPassword)
		auth.POST("/new-password", h.newPassword)
		auth.GET("/google_callback", h.googleCallback)
		auth.GET("/google_login", h.googleLogin)
		auth.GET("/microsoft_callback", h.microsoftCallback)
		auth.GET("/microsoft_login", h.microsoftLogin)
	}
}

// @Summary User SignUp
// @Tags auth
// @Description create user
// @ModuleID authSignUp
// @Accept  json
// @Produce json
// @Param input body model.UserSignUpInput true "sign up info"
// @Success 200 {object} ResponseData{data=model.AuthTokenWithUserResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/sign-up [post]
func (h *Handler) signUp(c *gin.Context) {
	var inp model.UserSignUpInput
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	token, err := h.authService.SignUp(c, inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	user, err := h.authService.FindUserByRefreshToken(c, token.RefreshToken)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	stripeCustomer, err := h.stripeService.CreateCustomer(c, user)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	user.CustomerID = stripeCustomer.ID

	response := &model.AuthTokenWithUserResponse{
		User: &model.UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Role:       user.Role,
			CustomerID: user.CustomerID,
		},
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		ExpirationTime: token.ExpirationTime,
	}

	h.setRefreshToken(c, token)

	c.JSON(http.StatusOK, response)
}

// @Summary User SignIn
// @Tags auth
// @Description login user
// @ModuleID authSignIn
// @Accept  json
// @Produce json
// @Param input body model.UserSignInInput true "sign in info"
// @Success 200 {object} ResponseData{data=model.AuthTokenWithUserResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/sign-in [post]
func (h *Handler) signIn(c *gin.Context) {
	var inp model.UserSignInInput
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	var bearerToken string
	auth := strings.Split(c.GetHeader(authorizationHeader), " ")
	if len(auth) == 2 {
		bearerToken = auth[1]
	}

	token, err := h.authService.SignIn(c, inp, bearerToken)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	response, err := h.getAuthTokenWithUserResponse(c, token)
	if err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Refresh User Token
// @Tags auth
// @Security ApiKeyAuth
// @Description update refresh token
// @ModuleID userRefreshToken
// @Accept  json
// @Produce json
// @Param input body model.AuthTokenRefreshInput true "refresh info"
// @Success 200 {object} ResponseData{data=model.AuthTokenWithUserResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/refresh [post]
func (h *Handler) refresh(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	inp := model.AuthTokenRefreshAndUserInput{UserID: userID}
	inp.RefreshToken, err = getRefreshToken(c)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	if len(inp.RefreshToken) == 0 {
		err = errors.New("refresh token length invalid")
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	token, err := h.authService.UpdateRefreshToken(c, inp)
	if err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	user, err := h.authService.FindUserByRefreshToken(c, token.RefreshToken)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	response := &model.AuthTokenWithUserResponse{
		User: &model.UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Role:       user.Role,
			CustomerID: user.CustomerID,
		},
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		ExpirationTime: token.ExpirationTime,
	}

	h.setRefreshToken(c, token)

	renderData(c, http.StatusOK, response)
}

// @Summary User Logout
// @Security ApiKeyAuth
// @Tags auth
// @Description delete refresh token
// @ModuleID authDeleteToken
// @Accept  json
// @Produce json
// @Param input body model.AuthTokenRefreshInput true "delete info"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/logout [post]
func (h *Handler) logout(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	inp := model.AuthTokenRefreshAndUserInput{UserID: userID}

	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
	}

	if err = h.authService.Logout(c, inp); err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	renderOK(c)
}

// @Summary Reset user password
// @Tags auth
// @Description reset password
// @ModuleID authResetPassword
// @Accept  json
// @Produce json
// @Param input body model.UserEmailInput true "reset password info"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/reset-password [post]
func (h *Handler) resetPassword(c *gin.Context) {
	var inp model.UserEmailInput
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	if err := h.authService.ResetPassword(c, inp); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary New user password
// @Tags auth
// @Description new password
// @ModuleID authNewPassword
// @Accept  json
// @Produce json
// @Param input body model.UserNewPasswordInput true "new password info"
// @Success 200 {object} ResponseData{data=model.AuthTokenWithUserResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/new-password [post]
func (h *Handler) newPassword(c *gin.Context) {
	var inp model.UserNewPasswordInput
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid input params")
		return
	}

	token, err := h.authService.NewPassword(c, inp)
	if err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	response, err := h.getAuthTokenWithUserResponse(c, token)
	if err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	c.JSON(http.StatusOK, response)
}

// @Summary User ConfirmEmail
// @Tags auth
// @Description confirm email user
// @ModuleID authConfirmEmail
// @Accept  json
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/confirm-email/{code} [get]
func (h *Handler) confirmEmail(c *gin.Context) {
	code := c.Params.ByName("code")
	token, err := h.authService.ConfirmEmail(c, code)
	if err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	response, err := h.getAuthTokenWithUserResponse(c, token)
	if err != nil {
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	c.JSON(http.StatusOK, response)
}

// @Summary User Resend Confirm Email
// @Tags auth
// @Description resend confirm email
// @ModuleID authResendConfirmEmail
// @Accept  json
// @Produce json
// @Param input body model.UserEmailInput true "user email"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/resend-confirm-email [post]
func (h *Handler) resendConfirmEmail(c *gin.Context) {
	var inp model.UserEmailInput
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	if err := h.authService.ResendConfirmEmail(c, &inp); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

func (h *Handler) getAuthTokenWithUserResponse(c *gin.Context, token *model.AuthTokenResponse) (*model.AuthTokenWithUserResponse, error) {
	user, err := h.authService.FindUserByRefreshToken(c, token.RefreshToken)
	if err != nil {
		return nil, err
	}

	response := &model.AuthTokenWithUserResponse{
		User: &model.UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Role:       user.Role,
			CustomerID: user.CustomerID,
		},
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		ExpirationTime: token.ExpirationTime,
	}

	h.setRefreshToken(c, token)

	return response, nil
}

// @Summary User GoogleCallback
// @Tags auth
// @Description google callback user
// @ModuleID googleCallback
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/google_callback [get]
func (h *Handler) googleLogin(c *gin.Context) {
	state := h.authService.RandToken()

	c.Set(stateKey, state)
	c.SetCookie(
		stateKey,
		state,
		60*60,
		"/",
		"."+h.HTTPConfig.Domain,
		true,
		true,
	)

	url := h.authService.GoogleLogin(c, state)

	renderData(c, http.StatusOK, url)

	c.Redirect(http.StatusTemporaryRedirect, url)
}

// @Summary User GoogleCallback
// @Tags auth
// @Description google callback user
// @ModuleID googleCallback
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.AuthTokenWithUserResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/google_callback [get]
func (h *Handler) googleCallback(c *gin.Context) {
	//localState, err := c.Cookie(stateKey)
	//if err != nil {
	//	logrus.Error(err)
	//	renderError(c, http.StatusBadRequest, err.Error())
	//	return
	//}

	googleState := c.Query(stateKey)
	googleCode := c.Query("code")

	token, err := h.authService.GoogleCallback(c, "localState", googleState, googleCode)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.authService.FindUserByRefreshToken(c, token.RefreshToken)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	if user.CustomerID == "" {
		stripeCustomer, err := h.stripeService.CreateCustomer(c, user)
		if err != nil {
			renderError(c, http.StatusBadRequest, err.Error())
			return
		}

		user.CustomerID = stripeCustomer.ID
	}

	response := &model.AuthTokenWithUserResponse{
		User: &model.UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Role:       user.Role,
			CustomerID: user.CustomerID,
		},
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		ExpirationTime: token.ExpirationTime,
	}

	h.setRefreshToken(c, token)

	c.JSON(http.StatusOK, response)
}

// @Summary User MicrosoftCallback
// @Tags auth
// @Description microsoft callback user
// @ModuleID microsoftCallback
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/microsoft_callback [get]
func (h *Handler) microsoftLogin(c *gin.Context) {
	state := h.authService.RandToken()

	c.Set(stateKey, state)
	c.SetCookie(
		stateKey,
		state,
		60*60,
		"/",
		"."+h.HTTPConfig.Domain,
		true,
		true,
	)

	url := h.authService.MicrosoftLogin(c, state)

	renderData(c, http.StatusOK, url)

	c.Redirect(http.StatusTemporaryRedirect, url)
}

// @Summary User MicrosoftCallback
// @Tags auth
// @Description microsoft callback user
// @ModuleID microsoftCallback
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.AuthTokenWithUserResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/auth/microsoft_callback [get]
func (h *Handler) microsoftCallback(c *gin.Context) {
	microsoftState := c.Query(stateKey)
	microsoftCode := c.Query("code")

	token, err := h.authService.MicrosoftCallback(c, "localState", microsoftState, microsoftCode)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.authService.FindUserByRefreshToken(c, token.RefreshToken)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	if user.CustomerID == "" {
		stripeCustomer, err := h.stripeService.CreateCustomer(c, user)
		if err != nil {
			renderError(c, http.StatusBadRequest, err.Error())
			return
		}

		user.CustomerID = stripeCustomer.ID
	}

	response := &model.AuthTokenWithUserResponse{
		User: &model.UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Role:       user.Role,
			CustomerID: user.CustomerID,
		},
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		ExpirationTime: token.ExpirationTime,
	}

	h.setRefreshToken(c, token)

	c.JSON(http.StatusOK, response)
}
