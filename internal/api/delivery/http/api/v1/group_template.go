package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

func (h *Handler) groupTemplateRoutesInit(api *gin.RouterGroup) {
	groupTemplate := api.Group("/group_templates", h.bearerIdentity)
	{
		groupTemplate.GET("", h.groupTemplateIndex)
		groupTemplate.POST("", h.bearerIdentityAdmin, h.groupTemplateCreate)
		groupTemplate.GET("/:group_template_id", h.groupTemplateShow)
		groupTemplate.PUT("/:group_template_id", h.bearerIdentityAdmin, h.groupTemplateUpdate)
		groupTemplate.DELETE("/:group_template_id", h.bearerIdentityAdmin, h.groupTemplateDelete)
	}

	groupTemplateStories := groupTemplate.Group("/:group_template_id/group_template_stories")
	{
		groupTemplateStories.GET("", h.groupTemplateStoryIndex)
		groupTemplateStories.POST("", h.bearerIdentityAdmin, h.groupTemplateStoryCreate)
		groupTemplateStories.GET("/:group_template_story_id", h.groupTemplateStoryShow)
		groupTemplateStories.PUT("/:group_template_story_id", h.bearerIdentityAdmin, h.groupTemplateStoryUpdate)
		groupTemplateStories.DELETE("/:group_template_story_id", h.bearerIdentityAdmin, h.groupTemplateStoryDelete)
		groupTemplateStories.POST("/update-statuses", h.groupTemplateStoryUpdateStatuses)
	}
}

// @Summary GroupTemplate Index
// @Tags groupTemplate
// @Security ApiKeyAuth
// @Description index group template
// @ModuleID groupTemplateIndex
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=[]model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates [get]
func (h *Handler) groupTemplateIndex(c *gin.Context) {
	groups, err := h.groupService.GroupTemplateIndex(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, groups)
}

// @Summary GroupTemplate Create
// @Tags groupTemplate
// @Security ApiKeyAuth
// @Description create group template
// @ModuleID groupTemplateCreate
// @Accept  json
// @Produce json
// @Param  input body model.GroupInputCreate true "group template create info"
// @Success 200 {object} ResponseData{data=model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates [post]
func (h *Handler) groupTemplateCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.GroupInputCreate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	group, err := h.groupService.GroupTemplateCreate(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, group)
}

// @Summary GroupTemplate Show
// @Tags groupTemplate
// @Security ApiKeyAuth
// @Description show group template
// @ModuleID groupTemplateShow
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Success 200 {object} ResponseData{data=model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id} [get]
func (h *Handler) groupTemplateShow(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")

	group, err := h.groupService.GroupTemplateShow(c, groupTemplateID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, group)
}

// @Summary GroupTemplate Update
// @Tags groupTemplate
// @Security ApiKeyAuth
// @Description update group template
// @ModuleID groupTemplateUpdate
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Param  input body model.GroupInputUpdate true "group update info"
// @Success 200 {object} ResponseData{data=model.Group}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id} [put]
func (h *Handler) groupTemplateUpdate(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")

	var inp model.GroupInputUpdate
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	group, err := h.groupService.GroupTemplateUpdate(c, groupTemplateID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, group)
}

// @Summary GroupTemplate Delete
// @Tags groupTemplate
// @Security ApiKeyAuth
// @Description delete group template
// @ModuleID GroupTemplateDelete
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id} [delete]
func (h *Handler) groupTemplateDelete(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")

	if err := h.groupService.GroupTemplateDelete(c, groupTemplateID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary Story Update Statuses
// @Tags story
// @Security ApiKeyAuth
// @Description update story statuses
// @ModuleID storyUpdateStatuses
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Param  input body model.StoryUpdateStatusesRequest true "status"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id}/group_template_stories/update-statuses [post]
func (h *Handler) groupTemplateStoryUpdateStatuses(c *gin.Context) {
	_, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	groupID := c.Params.ByName("group_template_id")

	var inp model.StoryUpdateStatusesRequest
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	err = h.storyService.GroupTemplateStoryUpdateStatuses(c, groupID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
