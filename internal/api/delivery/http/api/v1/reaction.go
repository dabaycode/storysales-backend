package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

func (h *Handler) reactionRoutesInit(api *gin.RouterGroup) {
	reaction := api.Group("/reactions", h.bearerIdentity)
	{
		reaction.POST("", h.reactionCreate)
	}
}

// @Summary Reaction Create
// @Tags reaction
// @Security ApiKeyAuth
// @Description create reaction
// @ModuleID reactionCreate
// @Accept  json
// @Produce json
// @Param  input body model.ReactionInputCreate true "group create info"
// @Success 200 {object} ResponseData{data=map[string]float64}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/reactions [post]
func (h *Handler) reactionCreate(c *gin.Context) {
	data := make(map[string]float64)
	var inp model.ReactionInputCreate
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	if inp.Locale == "" {
		inp.Locale = h.currentLocale(c)
	}

	group, err := h.groupService.GroupById(c, inp.GroupID.Hex())
	if err != nil {
		renderError(c, http.StatusNotFound, err.Error())
		return
	}
	app, err := h.appService.AppFindByID(c, group.AppID.Hex())
	if err != nil {
		renderError(c, http.StatusNotFound, err.Error())
		return
	}
	inp.AppID = app.ID
	inp.OwnerID = app.UserID

	err = h.reactionService.ReactionCreate(c, &inp, c.GetHeader(authorizationHeader))
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if inp.Type == model.ReactionTypeAnswer {
		reactrionFindBy := model.ReactionFindBy{
			Type:     inp.Type,
			WidgetID: inp.WidgetID,
		}
		data, err = h.reactionService.ReactionStatisticFindByCreate(c, &reactrionFindBy, inp.Value)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
	}

	renderData(c, http.StatusOK, data)

}
