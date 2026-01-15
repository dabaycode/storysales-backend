package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

func (h *Handler) userRoutesInit(api *gin.RouterGroup) {
	auth := api.Group("/users", h.bearerIdentity)
	{
		auth.GET("/whoami", h.whoami)
		auth.POST("/update-full-name", h.updateUserFullName)
	}
}

// @Summary User WhoAmI
// @Tags user
// @Security ApiKeyAuth
// @Description who am i
// @ModuleID userWhoAmI
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.UserWhoAmIResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/users/whoami [get]
func (h *Handler) whoami(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	user, err := h.userService.WhoAmI(c, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	limit, err := h.mauControl.GetUserMauLimit(c, userID)
	if err == nil {
		user.MauLimit = int(limit)
	}

	c.JSON(http.StatusOK, user)
}

// @Summary Update User FullName
// @Tags user
// @Security ApiKeyAuth
// @Description update user FullName
// @ModuleID updateUserFullName
// @Accept  json
// @Produce json
// @Param input body model.UserUpdateFullNameRequest true "user FullName"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/users/update-full-name [post]
func (h *Handler) updateUserFullName(c *gin.Context) {
	userID, err := h.getUserID(c)

	var inp model.UserUpdateFullNameRequest
	if err := c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	err = h.userService.UpdateUserFullName(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
