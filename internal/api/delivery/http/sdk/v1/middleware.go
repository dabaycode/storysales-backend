package v1

import (
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

const (
	authorizationHeader = "Authorization"
	localeHeader        = "Accept-Language"
	ok                  = "ok"

	ContextLocaleKey  = "locale"
	ContextOwnerIDKey = "ownerID"
	ContextAppIDKey   = "appID"
)

func (h *Handler) sdkIdentity(c *gin.Context) {
	parts := strings.Split(c.GetHeader(authorizationHeader), " ")
	if len(parts) != 2 {
		renderError(c, http.StatusUnauthorized, "SDK invalid auth header")
		return
	}
	sdkToken := parts[1]

	if len(sdkToken) != 36 {
		renderError(c, http.StatusUnauthorized, "SDK invalid auth header")
		return
	}

	app, err := h.appService.AppFindByTokenSDK(c, sdkToken)
	if err != nil {
		renderError(c, http.StatusUnauthorized, "SDK invalid app not found")
		return
	}

	if app.Domain != "" {
		origin := c.GetHeader("Origin")
		if extractHostname(origin) != app.Domain {
			renderError(c, http.StatusUnauthorized, "SDK invalid domain")
			return
		}
	}

	c.Set(ContextAppIDKey, app.ID.Hex())
	c.Set(ContextOwnerIDKey, app.UserID.Hex())
	c.Set(ContextLocaleKey, h.checkLocale(c, app))
}

func (h *Handler) sdkAuth(c *gin.Context) bool {
	parts := strings.Split(c.GetHeader(authorizationHeader), " ")
	if len(parts) != 2 {
		return false
	}
	return parts[0] == "SDK"
}

func (h *Handler) authToken(c *gin.Context) string {
	parts := strings.Split(c.GetHeader(authorizationHeader), " ")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

func (h *Handler) parsingDate(c *gin.Context) (string, string) {
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	if len(dateFrom) > 0 {
		dateFrom = strings.Replace(dateFrom, " ", "+", 1)
	}

	if len(dateTo) > 0 {
		dateTo = strings.Replace(dateTo, " ", "+", 1)
	}

	return dateFrom, dateTo
}

func (h *Handler) checkLocale(c *gin.Context, app model.App) string {
	locale := c.GetHeader(localeHeader)

	if slices.Contains(app.Localization.Languages, locale) {
		return locale
	} else {
		return app.Localization.Default
	}
}

func extractHostname(origin string) string {
	re := regexp.MustCompile(`(?i)^(?:null|(?:[a-z]+://([^:/]+)))`)
	matches := re.FindStringSubmatch(origin)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
