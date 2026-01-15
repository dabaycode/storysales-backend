package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

// @Summary Group Index
// @Tags group
// @Security ApiKeyAuth
// @Description index group
// @ModuleID appIndex
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param statistic query boolean false "Show statistic"
// @Param date_from query string false "Date from RFC3339"
// @Param date_to query string false "Date to RFC3339"
// @Success 200 {object} ResponseData{data=[]model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups [get]
func (h *Handler) groupIndex(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	dateFrom, dateTo := h.parsingDate(c)
	statistic := c.Query("statistic")

	groups, err := h.groupService.GroupIndex(c, appID, userID, statistic, dateFrom, dateTo, h.currentLocale(c), false)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, groups)
}

// @Summary Group Create
// @Tags group
// @Security ApiKeyAuth
// @Description create group
// @ModuleID groupCreate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param  input body model.GroupInputCreate true "group create info"
// @Success 200 {object} ResponseData{data=model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups [post]
func (h *Handler) groupCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")

	var inp model.GroupInputCreate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	group, err := h.groupService.GroupCreate(c, appID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, group)
}

// @Summary Group Show
// @Tags group
// @Security ApiKeyAuth
// @Description show group
// @ModuleID groupShow
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param statistic query boolean false "Show statistic"
// @Param date_from query string false "Date from RFC3339"
// @Param date_to query string false "Date to RFC3339"
// @Success 200 {object} ResponseData{data=model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id} [get]
func (h *Handler) groupShow(c *gin.Context) {
	appID := c.Params.ByName("app_id")
	groupID := c.Params.ByName("group_id")

	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dateFrom, dateTo := h.parsingDate(c)
	statistic := c.Query("statistic")

	group, err := h.groupService.GroupShow(c, appID, groupID, userID, statistic, dateFrom, dateTo, h.currentLocale(c), false)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, group)
}

// @Summary Group Update
// @Tags group
// @Security ApiKeyAuth
// @Description update group
// @ModuleID groupUpdate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Param  input body model.GroupInputUpdate true "group update info"
// @Success 200 {object} ResponseData{data=model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id} [put]
func (h *Handler) groupUpdate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	groupID := c.Params.ByName("group_id")

	var inp model.GroupInputUpdate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	group, err := h.groupService.GroupUpdate(c, appID, groupID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, group)
}

// @Summary Group Delete
// @Tags group
// @Security ApiKeyAuth
// @Description delete group
// @ModuleID groupDelete
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param group_id path string true "Group ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/groups/{group_id} [delete]
func (h *Handler) groupDelete(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	groupID := c.Params.ByName("group_id")

	if err = h.groupService.GroupDelete(c, appID, groupID, userID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
