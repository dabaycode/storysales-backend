package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

func (h *Handler) storageRoutesInit(api *gin.RouterGroup) {
	storage := api.Group("/storages", h.bearerIdentity)
	{
		storage.POST("", h.storageCreate)
		storage.GET("/:storage_id", h.storageShow)
		storage.PUT("/:storage_id", h.storageUpdate)
		storage.DELETE("/:storage_id", h.storageDelete)
	}
}

// @Summary Storage Show
// @Tags storage
// @Security ApiKeyAuth
// @Description show storage
// @ModuleID storageShow
// @Accept  mpfd
// @Produce json
// @Param storage_id path string true "Storage ID"
// @Success 200 {object} ResponseData{data=[]model.StorageResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/storages/{storage_id} [get]
func (h *Handler) storageShow(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	storageID := c.Params.ByName("storage_id")

	storage, err := h.storageService.StorageShow(c, storageID, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, storage)
}

// @Summary Storage Create
// @Tags storage
// @Security ApiKeyAuth
// @Description create storage
// @ModuleID storageCreate
// @Accept  mpfd
// @Produce json
// @Param input formData model.StorageInputCreate true "create params"
// @Param  file formData file true "file"
// @Success 200 {object} ResponseData{data=model.StorageResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/storages [post]
func (h *Handler) storageCreate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.StorageInputCreate
	if err = c.ShouldBind(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	singleFile := model.SingleFile{
		File:   file,
		Header: header,
	}

	storage, err := h.storageService.StorageCreate(c, userID, &inp, &singleFile)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, storage)
}

// @Summary Storage Update
// @Tags storage
// @Security ApiKeyAuth
// @Description update storage
// @ModuleID storageUpdate
// @Accept  mpfd
// @Produce json
// @Param storage_id path string true "Storage ID"
// @Param input formData model.StorageInputUpdate true "update params"
// @Param  file formData file true "file"
// @Success 200 {object} ResponseData{data=model.StorageResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/storages/{storage_id} [put]
func (h *Handler) storageUpdate(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	storageID := c.Params.ByName("storage_id")

	var inp model.StorageInputUpdate
	if err = c.ShouldBind(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	singleFile := model.SingleFile{
		File:   file,
		Header: header,
	}

	storage, err := h.storageService.StorageUpdate(c, storageID, userID, &inp, &singleFile)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, storage)
}

// @Summary Storage Delete
// @Tags storage
// @Security ApiKeyAuth
// @Description delete storage
// @ModuleID storageDelete
// @Accept  mpfd
// @Produce json
// @Param storage_id path string true "Storage ID"
// @Success 200 {object} ResponseOK
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/storages/{storage_id} [delete]
func (h *Handler) storageDelete(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	storageID := c.Params.ByName("storage_id")

	if err := h.storageService.StorageDelete(c, storageID, userID); err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderOK(c)
}
