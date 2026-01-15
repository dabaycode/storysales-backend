package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
)

type ResponseError struct {
	Error string      `json:"error" binding:"required" example:"error message"`
	Data  interface{} `json:"data"`
}

type ResponseData struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data" binding:"required"`
}

type ResponseOK struct {
	Error string `json:"error" binding:"required"`
	Data  string `json:"data" binding:"required" example:"ok"`
}

func renderError(c *gin.Context, statusCode int, error string) {
	logrus.Error(error)
	c.AbortWithStatusJSON(statusCode, ResponseError{Error: error, Data: nil})
}

func renderData(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, ResponseData{Data: data, Error: ""})
}

func renderOK(c *gin.Context) {
	c.JSON(http.StatusOK, ResponseOK{Data: "ok", Error: ""})
}
