package v1

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mileusna/useragent"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (h *Handler) reactionRoutesInit(api *gin.RouterGroup) {
	reaction := api.Group("/reactions")
	{
		reaction.POST("", h.reactionCreate)
	}
}

// @Summary Reaction Create
// @Tags sdk
// @Security ApiKeyAuth
// @Description create reaction
// @ModuleID reactionCreate
// @Accept  json
// @Produce json
// @Param  input body model.ReactionInputCreate true "group create info"
// @Success 200 {object} ResponseData{data=map[string]float64}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /sdk/v1/reactions [post]
func (h *Handler) reactionCreate(c *gin.Context) {
	data := make(map[string]float64)
	var inp model.ReactionInputCreate
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	if inp.Locale == "" {
		inp.Locale = c.GetHeader(localeHeader)
	}
	inp.Locale = strings.ToLower(inp.Locale)
	s := c.GetHeader("User-Agent")
	ua := useragent.Parse(s)
	if inp.OS == "" {
		inp.OS = ua.OS
	}
	if len(inp.Device) == 0 {
		if ua.Mobile {
			inp.Device = "mobile"
		} else if ua.Tablet {
			inp.Device = "tablet"
		} else if ua.Bot {
			inp.Device = "bot"
		} else {
			inp.Device = "desktop"
		}
	}

	IPCountry := c.GetHeader("CF-IPCountry")
	if IPCountry != "" {
		inp.Country = IPCountry
	}

	appStingID := c.GetString(ContextAppIDKey)
	if appStingID != "" {
		appObjectID, err := primitive.ObjectIDFromHex(appStingID)
		if err == nil {
			inp.AppID = appObjectID
		}
	}
	ownerStringID := c.GetString(ContextOwnerIDKey)
	if ownerStringID != "" {
		ownerObjectID, err := primitive.ObjectIDFromHex(ownerStringID)
		if err == nil {
			inp.OwnerID = ownerObjectID
		}
	}

	err := h.reactionService.ReactionCreate(c, &inp, c.GetHeader(authorizationHeader))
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
