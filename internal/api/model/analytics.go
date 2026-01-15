package model

import "time"

type AnalyticsPeriod string
type AnalyticsReportUnit string

const (
	AnalyticsPeriodDay   AnalyticsPeriod = "day"
	AnalyticsPeriodWeek  AnalyticsPeriod = "week"
	AnalyticsPeriodMonth AnalyticsPeriod = "month"

	AnalyticsReportUnitLocale  AnalyticsReportUnit = "locale"
	AnalyticsReportUnitCountry AnalyticsReportUnit = "country"
	AnalyticsReportUnitDevice  AnalyticsReportUnit = "device"
	AnalyticsReportUnitOS      AnalyticsReportUnit = "os"
	AnalyticsReportUnitApp     AnalyticsReportUnit = "app_id"
)

type AnalyticsUsers struct {
	Items []AnalyticsUsersUnit `json:"items"`
	Total uint64               `json:"total"`
}

type AnalyticsUsersUnit struct {
	Date  time.Time `json:"date"  ch:"date"`
	Total uint64    `json:"total" ch:"total"`
}

type AnalyticsApps struct {
	Apps  []AnalyticsAppsUnit `json:"apps"`
	Total uint64              `json:"total"`
}

type AnalyticsAppsUnit struct {
	AppID   string `json:"app_id"`
	AppName string `json:"app_name"`
	Total   uint64 `json:"total"`
}

type AnalyticsReportItem struct {
	Value string `json:"value" ch:"value"`
	Total uint64 `json:"total" ch:"total"`
}

type AnalyticsGroup struct {
	GroupID    string  `json:"group_id" ch:"group_id"`
	Open       uint64  `json:"open" ch:"open"`
	Click      uint64  `json:"click" ch:"click"`
	Impression uint64  `json:"impression" ch:"impression"`
	Duration   float64 `json:"duration" ch:"duration"`
	// CompletionRate float64 `json:"completion_rate" ch:"completion_rate"`
}

type AnalyticsStory struct {
	StoryID  string  `json:"story_id" ch:"story_id"`
	Action   uint64  `json:"action" ch:"action"`
	Open     uint64  `json:"open" ch:"open"`
	Next     uint64  `json:"next" ch:"next"`
	Back     uint64  `json:"back" ch:"back"`
	Close    uint64  `json:"close" ch:"close"`
	Duration float64 `json:"duration" ch:"duration"`
}

type AnalyticsWidget struct {
	WidgetID string `json:"widget_id" ch:"widget_id"`
	Value    string `json:"value" ch:"reaction_value"`
	Type     string `json:"type" ch:"reaction_type"`
	Total    uint64 `json:"total" ch:"total"`
}
