package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (h *Handler) analyticsRoutesInit(api *gin.RouterGroup) {
	analytics := api.Group("/analytics", h.bearerIdentity)
	{
		analytics.GET("/users", h.analyticsUsers)
		analytics.GET("/report", h.analyticsReport)
		analytics.GET("/widgets/:story_id", h.analyticsWidgets)
	}
}

// @Summary Users Analytics
// @Tags analytics
// @Security ApiKeyAuth
// @Description Users Analytics
// @Description Return the number of active users for MAU, WAU, DAU charts
// @ModuleID analyticsUsers
// @Accept  json
// @Produce json
// @Param start_date query string true "Start Date" Format(date)
// @Param end_date   query string true "End Date" Format(date)
// @Param interval   query string true "Interval" Enums(day, week, month)
// @Param app_id     query string false "App ID. If not provided, all the user's apps will be used"
// @Success 200 {object} ResponseData{data=[]model.AnalyticsUsersUnit}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/analytics/users [get]
func (h *Handler) analyticsUsers(c *gin.Context) {
	startDate, endDate, err := parseDateRange(c)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}
	interval, err := parseInterval(c)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}
	appID := c.Query("app_id")

	if appID == "" {
		userID, err := h.getUserID(c)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
		data, err := h.analyticsService.UsersByUser(c, userID, startDate, endDate, interval)

		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}

		renderData(c, http.StatusOK, data)
	} else {
		appID, err := primitive.ObjectIDFromHex(appID)
		if err != nil {
			err = errors.New("user id is of invalid type")
			logrus.Error(err)
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
		data, err := h.analyticsService.UsersByApp(c, appID, startDate, endDate, interval)

		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}

		renderData(c, http.StatusOK, data)
	}
}

// @Summary App Report
// @Tags analytics
// @Security ApiKeyAuth
// @Description App Report
// @Description Return the number of reactions for the app by defined unit
// @ModuleID analyticsReport
// @Accept  json
// @Produce json
// @Param start_date query string true "Start Date" Format(date)
// @Param end_date   query string true "End Date" Format(date)
// @Param unit       query string true "Unit" Enums(locale, country, device, os, app)
// @Param app_id     query string false "App ID. If not provided, all the user's apps will be used"
// @Success 200 {object} ResponseData{data=[]model.AnalyticsReportItem}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/analytics/report [get]
func (h *Handler) analyticsReport(c *gin.Context) {
	startDate, endDate, err := parseDateRange(c)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}
	unit, err := parseUnit(c)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	var data []model.AnalyticsReportItem
	appIDString := c.Query("app_id")
	if appIDString == "" {
		userID, err := h.getUserID(c)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
		data, err = h.analyticsService.ReportByOwner(c, userID, startDate, endDate, unit)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		appID, err := primitive.ObjectIDFromHex(appIDString)
		if err != nil {
			err = errors.New("app id is of invalid type")
			logrus.Error(err)
			renderError(c, http.StatusBadRequest, err.Error())
			return
		}
		data, err = h.analyticsService.ReportByApp(c, appID, startDate, endDate, unit)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err.Error())
			return
		}
	}

	renderData(c, http.StatusOK, data)
}

// @Summary Widgets Analytics
// @Tags analytics
// @Security ApiKeyAuth
// @Description Widgtes Report
// @Description Return the number of reactions for the widgets by defined story
// @ModuleID analyticsWidgets
// @Accept  json
// @Produce json
// @Param story_id   path string true "Story ID"
// @Param start_date query string true "Start Date" Format(date)
// @Param end_date   query string true "End Date" Format(date)
// @Success 200 {object} ResponseData{data=map[string]model.WidgetStatistic}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/analytics/widgets/{story_id} [get]
func (h *Handler) analyticsWidgets(c *gin.Context) {
	startDate, endDate, err := parseDateRange(c)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}
	storyIdString := c.Params.ByName("story_id")
	storyId, err := primitive.ObjectIDFromHex(storyIdString)
	if err != nil {
		err = errors.New("story id is of invalid type")
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}
	widgets, err := h.analyticsService.WidgetsByStory(c, storyId, startDate, endDate)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}
	renderData(c, http.StatusOK, widgets)
}

func parseDateRange(c *gin.Context) (time.Time, time.Time, error) {
	startDateString := c.Query("start_date")
	endDateString := c.Query("end_date")

	var startTime, endTime time.Time
	var err error
	if startTime, err = time.Parse("2006-01-02", startDateString); err != nil {
		logrus.Error(err)
		return time.Time{}, time.Time{}, err
	}
	if endTime, err = time.Parse("2006-01-02", endDateString); err != nil {
		logrus.Error(err)
		return time.Time{}, time.Time{}, err
	}
	endTime = endTime.Add(24 * time.Hour).Add(-time.Second)

	return startTime, endTime, nil
}

func parseInterval(c *gin.Context) (model.AnalyticsPeriod, error) {
	interval := c.Query("interval")
	switch interval {
	case "day":
		return model.AnalyticsPeriodDay, nil
	case "week":
		return model.AnalyticsPeriodWeek, nil
	case "month":
		return model.AnalyticsPeriodMonth, nil
	default:
		return "", errors.New("invalid interval")
	}
}

func parseUnit(c *gin.Context) (model.AnalyticsReportUnit, error) {
	unit := c.Query("unit")
	switch unit {
	case "locale":
		return model.AnalyticsReportUnitLocale, nil
	case "country":
		return model.AnalyticsReportUnitCountry, nil
	case "device":
		return model.AnalyticsReportUnitDevice, nil
	case "os":
		return model.AnalyticsReportUnitOS, nil
	case "app":
		return model.AnalyticsReportUnitApp, nil
	default:
		return "", errors.New("invalid unit")
	}
}
