package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

func (h *Handler) shortRoutesInit(api *gin.RouterGroup) {
	short := api.Group("/shorts")
	{
		short.POST("", h.bearerIdentity, h.shortCreate)
		short.GET("/:id", h.shortShow)
	}
}

// @Summary Short Create
// @Tags short
// @Security ApiKeyAuth
// @Description create short
// @ModuleID createShort
// @Accept json
// @Produce json
// @Param  input body model.ShortInputCreate true "short create info"
// @Success 200 {object} ResponseData{data=model.ShortInputCreate}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/shorts [post]
func (h *Handler) shortCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.ShortInputCreate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	short, err := h.shortService.ShortCreate(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, 200, short)
}

// @Summary Short Show
// @Tags short
// @Security ApiKeyAuth
// @Description show short
// @ModuleID shortShow
// @Accept  mpfd
// @Produce json
// @Param short_id path string true "Short ID"
// @Success 200 {object} ResponseData{data=[]model.ShortResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/shorts/{id} [get]
func (h *Handler) shortShow(c *gin.Context) {
	shortID := c.Params.ByName("id")

	short, err := h.shortService.ShortFindByID(c, shortID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, short)
}
