package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

// @Summary Story Index
// @Tags story
// @Security ApiKeyAuth
// @Description index story
// @ModuleID appIndex
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param statistic query boolean false "Show statistic"
// @Param date_from query string false "Date from RFC3339"
// @Param date_to query string false "Date to RFC3339"
// @Success 200 {object} ResponseData{data=[]model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id}/stories [get]
func (h *Handler) storyIndex(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	groupID := c.Params.ByName("group_id")

	dateFrom, dateTo := h.parsingDate(c)
	statistic := c.Query("statistic")

	stories, err := h.storyService.StoryIndex(c, appID, groupID, userID, statistic, dateFrom, dateTo, h.currentLocale(c), false)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stories)
}

// @Summary Story Update Statuses
// @Tags story
// @Security ApiKeyAuth
// @Description update story statuses
// @ModuleID storyUpdateStatuses
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param  input body model.StoryUpdateStatusesRequest true "status"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id}/stories/update-statuses [post]
func (h *Handler) storyUpdateStatuses(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	groupID := c.Params.ByName("group_id")

	var inp model.StoryUpdateStatusesRequest
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	err = h.storyService.StoryUpdateStatuses(c, appID, groupID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary Story Create
// @Tags story
// @Security ApiKeyAuth
// @Description create story
// @ModuleID storyCreate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param  input body model.StoryInputCreate true "story create info"
// @Success 200 {object} ResponseData{data=model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id}/stories [post]
func (h *Handler) storyCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	groupID := c.Params.ByName("group_id")

	var inp model.StoryInputCreate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	story, err := h.storyService.StoryCreate(c, appID, groupID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, story)
}

// @Summary Story Show
// @Tags story
// @Security ApiKeyAuth
// @Description show story
// @ModuleID storyShow
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param story_id path string true "Story ID"
// @Param statistic query boolean false "Show statistic"
// @Param date_from query string false "Date from RFC3339"
// @Param date_to query string false "Date to RFC3339"
// @Success 200 {object} ResponseData{data=model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id}/stories/{story_id} [get]
func (h *Handler) storyShow(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	storyID := c.Params.ByName("story_id")
	groupID := c.Params.ByName("group_id")

	dateFrom, dateTo := h.parsingDate(c)
	statistic := c.Query("statistic")

	stories, err := h.storyService.StoryShow(c, appID, groupID, storyID, userID, statistic, dateFrom, dateTo, h.currentLocale(c), false)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stories)
}

// @Summary Story Update
// @Tags story
// @Security ApiKeyAuth
// @Description update story
// @ModuleID storyUpdate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param story_id path string true "Story ID"
// @Param  input body model.StoryInputUpdate true "story update info"
// @Success 200 {object} ResponseData{data=model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id}/stories/{story_id} [put]
func (h *Handler) storyUpdate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	storyID := c.Params.ByName("story_id")
	groupID := c.Params.ByName("group_id")

	var inp model.StoryInputUpdate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	story, err := h.storyService.StoryUpdate(c, appID, groupID, storyID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, story)
}

// @Summary Story Delete
// @Tags story
// @Security ApiKeyAuth
// @Description delete story
// @ModuleID storyDelete
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param story_id path string true "Story ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id}/stories/{story_id} [delete]
func (h *Handler) storyDelete(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	storyID := c.Params.ByName("story_id")
	groupID := c.Params.ByName("group_id")

	if err = h.storyService.StoryDelete(c, appID, groupID, storyID, userID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
