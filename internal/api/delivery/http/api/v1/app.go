package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

func (h *Handler) appRoutesInit(api *gin.RouterGroup) {
	app := api.Group("/apps")
	{
		app.GET("", h.bearerIdentity, h.appIndex)
		app.POST("", h.bearerIdentity, h.appCreate)
		app.GET("/:app_id", h.bearerIdentity, h.appShow)
		app.PUT("/:app_id", h.bearerIdentity, h.appUpdate)
		app.GET("/stories_count", h.bearerIdentity, h.appStoriesCount)
		app.DELETE("/:app_id", h.bearerIdentity, h.appDelete)

		groups := app.Group("/:app_id/groups", h.bearerIdentity)
		{
			groups.GET("", h.groupIndex)
			groups.POST("", h.groupCreate)
			groups.GET("/:group_id", h.groupShow)
			groups.PUT("/:group_id", h.groupUpdate)
			groups.DELETE("/:group_id", h.groupDelete)
		}

		collaborations := app.Group("/:app_id/collaborations")
		{
			collaborations.GET("", h.bearerIdentity, h.collaborationIndex)
			collaborations.POST("", h.bearerIdentity, h.collaborationCreate)
			collaborations.PUT("/:collaboration_id", h.bearerIdentity, h.collaborationUpdate)
			collaborations.GET("/:collaboration_id/resend", h.bearerIdentity, h.collaborationResend)
			collaborations.GET("/:collaboration_id/confirm", h.collaborationConfirm)
			collaborations.GET("/:collaboration_id/decline", h.collaborationDecline)
			collaborations.DELETE("/:collaboration_id", h.bearerIdentity, h.collaborationDelete)
		}

		stories := app.Group("/:app_id/groups/:group_id/stories", h.bearerIdentity)
		{
			stories.GET("", h.storyIndex)
			stories.POST("", h.storyCreate)
			stories.POST("/update-statuses", h.storyUpdateStatuses)
			stories.GET("/:story_id", h.storyShow)
			stories.PUT("/:story_id", h.storyUpdate)
			stories.DELETE("/:story_id", h.storyDelete)
		}
	}
}

// @Summary App Index
// @Tags app
// @Security ApiKeyAuth
// @Description index app
// @ModuleID appIndex
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=[]model.App}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps [get]
func (h *Handler) appIndex(c *gin.Context) {
	var apps []model.App

	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	apps, err = h.appService.AppIndex(c, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, apps)
}

// @Summary App Create
// @Tags app
// @Security ApiKeyAuth
// @Description create api
// @ModuleID appCreate
// @Accept  json
// @Produce json
// @Param input body model.AppInputCreate true "api create info"
// @Success 200 {object} ResponseData{data=model.App}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps [post]
func (h *Handler) appCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.AppInputCreate
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	app, err := h.appService.AppCreate(c, inp, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, app)
}

// @Summary App Show
// @Tags app
// @Security ApiKeyAuth
// @Description show app
// @ModuleID appShow
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Success 200 {object} ResponseData{data=model.AppShowWithUserData}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id} [get]
func (h *Handler) appShow(c *gin.Context) {
	id := c.Params.ByName("app_id")

	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	app, err := h.appService.AppShowWithUserData(c, id, userID)

	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, app)
}

// @Summary App Update
// @Tags app
// @Security ApiKeyAuth
// @Description update app
// @ModuleID appUpdate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param input body model.AppInputUpdate true "app update info"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id} [put]
func (h *Handler) appUpdate(c *gin.Context) {
	appID := c.Params.ByName("app_id")

	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.AppInputUpdate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	err = h.appService.AppUpdate(c, inp, appID, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary App Stories Count
// @Tags app
// @Security ApiKeyAuth
// @Description stories count
// @ModuleID appStoriesCount
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.AppStoriesCountResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/stories_count [get]
func (h *Handler) appStoriesCount(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appStoriesCount, err := h.appService.AppStoriesCount(c, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, appStoriesCount)
}

// @Summary App Delete
// @Tags app
// @Security ApiKeyAuth
// @Description delete app
// @ModuleID appDelete
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id} [delete]
func (h *Handler) appDelete(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	id := c.Params.ByName("app_id")

	if err = h.appService.AppDelete(c, id, userID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
