package v1

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/service"
	"gitlab.com/softeamapps/storysdk-backend/pkg/auth"
)

type Handler struct {
	appService           service.App
	authService          service.Auth
	collaborationService service.Collaboration
	groupService         service.Group
	HTTPConfig           *config.HTTPConfig
	staticService        service.Static
	storageService       service.Storage
	storyService         service.Story
	stripeService        service.Stripe
	reactionService      service.Reaction
	analyticsService     service.Analytics
	shortService         service.Short
	tokenManager         *auth.Manager
	userService          service.User
	mauControl           service.UsageControl
}

func NewApiHandler(
	appService service.App,
	authService service.Auth,
	collaborationService service.Collaboration,
	groupService service.Group,
	HTTPConfig *config.HTTPConfig,
	reactionService service.Reaction,
	analyticsService service.Analytics,
	staticService service.Static,
	storageService service.Storage,
	storyService service.Story,
	stripeService service.Stripe,
	shortService service.Short,
	tokenManager *auth.Manager,
	userService service.User,
	mauControl service.UsageControl,
) *Handler {
	return &Handler{
		appService:           appService,
		authService:          authService,
		collaborationService: collaborationService,
		groupService:         groupService,
		HTTPConfig:           HTTPConfig,
		staticService:        staticService,
		storageService:       storageService,
		storyService:         storyService,
		stripeService:        stripeService,
		reactionService:      reactionService,
		analyticsService:     analyticsService,
		shortService:         shortService,
		tokenManager:         tokenManager,
		userService:          userService,
		mauControl:           mauControl,
	}
}

func (h *Handler) InitApi(api *gin.RouterGroup) {
	v1 := api.Group("/v1")
	{
		h.appRoutesInit(v1)
		h.authRoutesInit(v1)
		h.groupTemplateRoutesInit(v1)
		h.reactionRoutesInit(v1)
		h.analyticsRoutesInit(v1)
		h.shortRoutesInit(v1)
		h.staticRoutesInit(v1)
		h.storageRoutesInit(v1)
		h.stripeRoutesInit(v1)
		h.userRoutesInit(v1)
	}
}
