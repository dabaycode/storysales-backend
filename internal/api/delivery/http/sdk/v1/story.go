package v1

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (h *Handler) storyRoutesInit(sdk *gin.RouterGroup) {
	stories := sdk.Group("/groups/:group_id/stories")
	{
		stories.GET("", h.storyIndex)
		stories.HEAD("", h.storyIndexHead)
	}
}

// @Summary Story Index
// @Tags sdk
// @Security ApiKeyAuth
// @Description index story
// @ModuleID appIndex
// @Accept  json
// @Produce json
// @Param group_id path string true "Group ID"
// @Success 200 {object} ResponseData{data=[]model.StorySDKResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/groups/{group_id}/stories [get]
func (h *Handler) storyIndex(c *gin.Context) {
	groupID := c.Params.ByName("group_id")

	group, err := h.groupService.GroupById(c, groupID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	app, err := h.appService.AppFindByID(c, group.AppID.Hex())
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	currentLocale := h.checkLocale(c, app)
	defaultLocale := app.Localization.Default

	appStingID := c.GetString(ContextAppIDKey)
	userID, err := primitive.ObjectIDFromHex(c.GetString(ContextOwnerIDKey))
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	stories, err := h.storyService.StoryIndex(c, appStingID, groupID, userID, "", "", "", currentLocale, true)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	defaultStories := stories
	if defaultLocale != currentLocale {
		defaultStories, err = h.storyService.StoryIndex(c, appStingID, groupID, userID, "", "", "", defaultLocale, true)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
		// This case impossible. But we trying to avoid panic
		if len(defaultStories) != len(stories) {
			defaultStories = stories
		}
	}

	var updatedAt time.Time
	storiesSDK := make([]model.StorySDKResponse, 0)
	for i, story := range stories {
		if !story.UpdatedAt.IsZero() && story.UpdatedAt.After(updatedAt) {
			updatedAt = story.UpdatedAt
		}
		data := h.storyService.StoryToSDK(&story, currentLocale)
		if data.StoryData.IsHidden {
			continue
		}
		if data.StoryData.Status == model.StoryStatusDraft {
			if defaultLocale != currentLocale {
				defaultStory := h.storyService.StoryToSDK(&defaultStories[i], defaultLocale)
				if defaultStory.StoryData.Status == model.StoryStatusActive {
					storiesSDK = append(storiesSDK, defaultStory)
				}
			}
		} else {
			storiesSDK = append(storiesSDK, data)
		}
	}
	if !updatedAt.IsZero() {
		c.Header("Last-Modified", updatedAt.UTC().Format(http.TimeFormat))
	}

	renderData(c, http.StatusOK, storiesSDK)
}

// @Summary Story Index Head
// @Tags sdk
// @Security ApiKeyAuth
// @Description index story head request
// @ModuleID storyIndexHead
// @Accept  json
// @Produce json
// @Param group_id path string true "Group ID"
// @Success 200
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/groups/{group_id}/stories [head]
func (h *Handler) storyIndexHead(c *gin.Context) {
	groupID := c.Params.ByName("group_id")
	appStingID := c.GetString(ContextAppIDKey)
	userID, err := primitive.ObjectIDFromHex(c.GetString(ContextOwnerIDKey))
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	updatedAt, err := h.storyService.StoryIndexUpdatedAt(c, appStingID, groupID, userID, true)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if !updatedAt.IsZero() {
		c.Header("Last-Modified", updatedAt.UTC().Format(http.TimeFormat))
	}
	c.Status(http.StatusOK)
}
