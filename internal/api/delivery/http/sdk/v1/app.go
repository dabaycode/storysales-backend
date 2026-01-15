package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) appRoutesInit(sdk *gin.RouterGroup) {
	app := sdk.Group("/app")
	{
		app.GET("", h.app)
		app.HEAD("", h.appHeader)
	}
}

// @Summary App
// @Tags sdk
// @Security ApiKeyAuth
// @Description app
// @ModuleID app
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.App}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/app [get]
func (h *Handler) app(c *gin.Context) {
	sdkToken := h.authToken(c)
	app, err := h.appService.AppFindByTokenSDK(c, sdkToken)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	hasPremium, err := h.controlService.GetPremiumStatus(c, app.UserID)
	if err == nil {
		app.PremiumOwner = &hasPremium
	}
	if !app.UpdatedAt.IsZero() {
		c.Header("Last-Modified", app.UpdatedAt.UTC().Format(http.TimeFormat))
	}
	renderData(c, http.StatusOK, app)
}

// @Summary App
// @Tags sdk
// @Security ApiKeyAuth
// @Description app
// @ModuleID app
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/app [head]
func (h *Handler) appHeader(c *gin.Context) {
	sdkToken := h.authToken(c)
	updatedAt, err := h.appService.AppByTokenSDKUpdatedAt(c, sdkToken)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if !updatedAt.IsZero() {
		c.Header("Last-Modified", updatedAt.UTC().Format(http.TimeFormat))
	}
	c.Status(http.StatusOK)
}
