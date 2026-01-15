package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/pkg/browser"
	"net/http"
)

func (h *Handler) staticRoutesInit(api *gin.RouterGroup) {
	auth := api.Group("/static")
	{
		auth.GET("/locales", h.locales)
		auth.POST("/html2img", h.html2img)
	}
}

// @Summary Locales Preview
// @Tags static
// @Description static locales
// @ModuleID localesIndex
// @Accept json
// @Produce json
// @Success 200 {object} ResponseData{data=[]model.Locale}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/static/locales [get]
func (h *Handler) locales(c *gin.Context) {
	renderData(c, http.StatusOK, model.Locales)
}

// @Summary HTML to image
// @Tags static
// @Description html to img
// @ModuleID htmlToImage
// @Accept json
// @Produce json
// @Param  input body browser.Html2Image true "html info"
// @Success 200 {object} ResponseData{data=string}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/static/html2img [post]
func (h *Handler) html2img(c *gin.Context) {
	var inp browser.Html2Image
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	buf, err := h.staticService.HtmlToImage(c, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, buf)
}
