package v1

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (h *Handler) groupRoutesInit(sdk *gin.RouterGroup) {
	groups := sdk.Group("/groups")
	{
		groups.GET("", h.groupIndex)
		groups.GET("/:group_id", h.groupShow)

		groups.HEAD("", h.groupIndexHead)
		groups.HEAD("/:group_id", h.groupShowHead)
	}
}

// @Summary Group Index
// @Tags sdk
// @Security ApiKeyAuth
// @Description index group
// @ModuleID groupIndex
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=[]model.GroupSDKResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/groups [get]
func (h *Handler) groupIndex(c *gin.Context) {
	currentLocale := c.GetString(ContextLocaleKey)
	appStingID := c.GetString(ContextAppIDKey)
	userID, err := primitive.ObjectIDFromHex(c.GetString(ContextOwnerIDKey))
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	groups, err := h.groupService.GroupIndex(c, appStingID, userID, "", "", "", currentLocale, true)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	groupsSDK := make([]model.GroupSDKResponse, 0)
	for _, group := range groups {
		groupsSDK = append(groupsSDK, h.groupService.GroupToGroupSDK(&group, currentLocale))
	}

	var updatedAt time.Time
	for _, group := range groupsSDK {
		if group.UpdatedAt.After(updatedAt) || updatedAt.IsZero() {
			updatedAt = group.UpdatedAt
		}
	}
	if !updatedAt.IsZero() {
		c.Header("Last-Modified", updatedAt.UTC().Format(http.TimeFormat))
	}
	renderData(c, http.StatusOK, groupsSDK)
}

// @Summary Group Index Head
// @Tags sdk
// @Security ApiKeyAuth
// @Description index group head request
// @ModuleID groupIndexHead
// @Accept  json
// @Produce json
// @Success 200
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/groups [head]
func (h *Handler) groupIndexHead(c *gin.Context) {
	appStingID := c.GetString(ContextAppIDKey)
	updatedAt, err := h.groupService.GroupIndexUpdatedAt(c, appStingID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if !updatedAt.IsZero() {
		c.Header("Last-Modified", updatedAt.UTC().Format(http.TimeFormat))
	}
	c.Status(http.StatusOK)
}

// @Summary Group Show
// @Tags sdk
// @Security ApiKeyAuth
// @Description show group
// @ModuleID groupShow
// @Accept  json
// @Produce json
// @Param group_id path string true "Group ID"
// @Success 200 {object} ResponseData{data=model.GroupSDKResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/groups/{group_id} [get]
func (h *Handler) groupShow(c *gin.Context) {
	groupID := c.Params.ByName("group_id")
	currentLocale := c.GetString(ContextLocaleKey)
	appStingID := c.GetString(ContextAppIDKey)
	userID, err := primitive.ObjectIDFromHex(c.GetString(ContextOwnerIDKey))
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	group, err := h.groupService.GroupShow(c, appStingID, groupID, userID, "", "", "", currentLocale, true)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	groupSDK := h.groupService.GroupToGroupSDK(group, currentLocale)
	if !groupSDK.UpdatedAt.IsZero() {
		c.Header("Last-Modified", groupSDK.UpdatedAt.UTC().Format(http.TimeFormat))
	}

	renderData(c, http.StatusOK, groupSDK)
}

// @Summary Group Show Head
// @Tags sdk
// @Security ApiKeyAuth
// @Description show group head request
// @ModuleID groupShowHead
// @Accept  json
// @Produce json
// @Param group_id path string true "Group ID"
// @Success 200
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/groups/{group_id} [head]
func (h *Handler) groupShowHead(c *gin.Context) {
	groupID := c.Params.ByName("group_id")
	updatedAt, err := h.groupService.GroupShowUpdatedAt(c, groupID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if !updatedAt.IsZero() {
		c.Header("Last-Modified", updatedAt.UTC().Format(http.TimeFormat))
	}
	c.Status(http.StatusOK)
}
