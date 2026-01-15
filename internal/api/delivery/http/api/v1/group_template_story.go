package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

// @Summary GroupTemplateStory Index
// @Tags groupTemplateStory
// @Security ApiKeyAuth
// @Description index group template story
// @ModuleID GroupTemplateStoryIndex
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Success 200 {object} ResponseData{data=[]model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id}/group_template_stories [get]
func (h *Handler) groupTemplateStoryIndex(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")

	stories, err := h.storyService.GroupTemplateStoryIndex(c, groupTemplateID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stories)
}

// @Summary GroupTemplateStory Create
// @Tags groupTemplateStory
// @Security ApiKeyAuth
// @Description create group template story
// @ModuleID GroupTemplateStoryCreate
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Param  input body model.StoryInputCreate true "group template story create info"
// @Success 200 {object} ResponseData{data=model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id}/group_template_stories [post]
func (h *Handler) groupTemplateStoryCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	groupTemplateID := c.Params.ByName("group_template_id")

	var inp model.StoryInputCreate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	group, err := h.storyService.GroupTemplateStoryCreate(c, groupTemplateID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, group)
}

// @Summary GroupTemplateStory Show
// @Tags groupTemplateStory
// @Security ApiKeyAuth
// @Description show group template story
// @ModuleID GroupTemplateStoryShow
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Success 200 {object} ResponseData{data=model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id}/group_template_stories/{group_template_story_id} [get]
func (h *Handler) groupTemplateStoryShow(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")
	groupTemplateStoryID := c.Params.ByName("group_template_story_id")

	stories, err := h.storyService.GroupTemplateStoryShow(c, groupTemplateID, groupTemplateStoryID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stories)
}

// @Summary GroupTemplateStory Update
// @Tags groupTemplateStory
// @Security ApiKeyAuth
// @Description update group template story
// @ModuleID GroupTemplateStoryUpdate
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Param  input body model.StoryInputUpdate true "group template story update info"
// @Success 200 {object} ResponseData{data=model.Story}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id}/group_template_stories/{group_template_story_id} [put]
func (h *Handler) groupTemplateStoryUpdate(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")
	groupTemplateStoryID := c.Params.ByName("group_template_story_id")

	var inp model.StoryInputUpdate
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	group, err := h.storyService.GroupTemplateStoryUpdate(c, groupTemplateID, groupTemplateStoryID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, group)
}

// @Summary GroupTemplateStory Delete
// @Tags groupTemplateStory
// @Security ApiKeyAuth
// @Description delete group template story
// @ModuleID GroupTemplateStoryDelete
// @Accept  json
// @Produce json
// @Param group_template_id path string true "Group ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/group_templates/{group_template_id}/group_template_stories/{group_template_story_id} [delete]
func (h *Handler) groupTemplateStoryDelete(c *gin.Context) {
	groupTemplateID := c.Params.ByName("group_template_id")
	groupTemplateStoryID := c.Params.ByName("group_template_story_id")

	if err := h.storyService.GroupTemplateStoryDelete(c, groupTemplateID, groupTemplateStoryID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
