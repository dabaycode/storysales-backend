package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

// @Summary Collaboration Index
// @Tags collaboration
// @Security ApiKeyAuth
// @Description index collaboration
// @ModuleID collaborationIndex
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Success 200 {object} ResponseData{data=[]model.Collaboration}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations [get]
func (h *Handler) collaborationIndex(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")

	collaborations, err := h.collaborationService.CollaborationIndex(c, appID, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, collaborations)
}

// @Summary Collaboration Create
// @Tags collaboration
// @Security ApiKeyAuth
// @Description create collaboration
// @ModuleID collaborationCreate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param input body model.CollaborationInputCreate true "create params"
// @Success 200 {object} ResponseData{data=model.CollaboratorResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations [post]
func (h *Handler) collaborationCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")

	var inp model.CollaborationInputCreate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	collaboration, err := h.collaborationService.CollaborationCreate(c, appID, userID, &inp)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, collaboration)
}

// @Summary Collaboration Update
// @Tags collaboration
// @Security ApiKeyAuth
// @Description update collaboration
// @ModuleID collaborationUpdate
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param collaboration_id path string true "Collaboration ID"
// @Param input body model.CollaborationInputUpdate true "update params"
// @Success 200 {object} ResponseData{data=model.CollaboratorResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations/{collaboration_id} [put]
func (h *Handler) collaborationUpdate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	collaborationID := c.Params.ByName("collaboration_id")

	var inp model.CollaborationInputUpdate
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	collaboration, err := h.collaborationService.CollaborationUpdate(c, appID, collaborationID, userID, &inp)
	if err != nil {
		logrus.Error(err)
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, collaboration)
}

// @Summary Collaboration Delete
// @Tags collaboration
// @Security ApiKeyAuth
// @Description delete collaboration
// @ModuleID collaborationDelete
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param collaboration_id path string true "Collaboration ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations/{collaboration_id} [delete]
func (h *Handler) collaborationDelete(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	collaborationID := c.Params.ByName("collaboration_id")

	if err = h.collaborationService.CollaborationDelete(c, appID, collaborationID, userID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary CollaborationResend
// @Tags collaboration
// @Security ApiKeyAuth
// @Description resend collaboration
// @ModuleID collaborationResend
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param collaboration_id path string true "Collaboration ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations/{collaboration_id}/resend [get]
func (h *Handler) collaborationResend(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	appID := c.Params.ByName("app_id")
	collaborationID := c.Params.ByName("collaboration_id")

	if err = h.collaborationService.CollaborationResend(c, appID, collaborationID, userID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary Collaboration Confirm
// @Tags collaboration
// @Description confirm collaboration
// @ModuleID collaborationConfirm
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param collaboration_id path string true "Collaboration ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations/{collaboration_id}/confirm [get]
func (h *Handler) collaborationConfirm(c *gin.Context) {
	appID := c.Params.ByName("app_id")
	collaborationID := c.Params.ByName("collaboration_id")

	status := model.CollaborationStatusConfirm

	if err := h.collaborationService.CollaborationEmailUpdateStatus(c, appID, collaborationID, status); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}

// @Summary Collaboration Decline
// @Tags collaboration
// @Description decline collaboration
// @ModuleID collaborationDecline
// @Accept  json
// @Produce json
// @Param app_id path string true "App ID"
// @Param collaboration_id path string true "Collaboration ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/apps/{app_id}/collaborations/{collaboration_id}/decline [get]
func (h *Handler) collaborationDecline(c *gin.Context) {
	appID := c.Params.ByName("app_id")
	collaborationID := c.Params.ByName("collaboration_id")
	status := model.CollaborationStatusDecline

	if err := h.collaborationService.CollaborationEmailUpdateStatus(c, appID, collaborationID, status); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
