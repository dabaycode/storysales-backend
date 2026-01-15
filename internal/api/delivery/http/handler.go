package http

import (
	"github.com/gin-gonic/gin"
	"github.com/newrelic/go-agent/v3/integrations/nrgin"
	"github.com/newrelic/go-agent/v3/newrelic"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	apiV1 "gitlab.com/softeamapps/storysdk-backend/internal/api/delivery/http/api/v1"
	sdkV1 "gitlab.com/softeamapps/storysdk-backend/internal/api/delivery/http/sdk/v1"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/service"
	"gitlab.com/softeamapps/storysdk-backend/pkg/auth"
)

type Handler struct {
	appService           service.App
	authService          service.Auth
	collaborationService service.Collaboration
	groupService         service.Group
	HTTPConfig           *config.HTTPConfig
	reactionService      service.Reaction
	analytcsService      service.Analytics
	staticService        service.Static
	storageService       service.Storage
	storyService         service.Story
	stripeService        service.Stripe
	shortService         service.Short
	tokenManager         *auth.Manager
	userService          service.User
	mauControlService    service.UsageControl
}

func NewHandler(services *service.Service, tokenManager *auth.Manager, HTTPConfig *config.HTTPConfig) *Handler {
	return &Handler{
		appService:           services.App,
		authService:          services.Auth,
		collaborationService: services.Collaboration,
		groupService:         services.Group,
		HTTPConfig:           HTTPConfig,
		reactionService:      services.Reaction,
		analytcsService:      services.Analytics,
		staticService:        services.Static,
		storageService:       services.Storage,
		storyService:         services.Story,
		stripeService:        services.Stripe,
		shortService:         services.Short,
		tokenManager:         tokenManager,
		userService:          services.User,
		mauControlService:    services.UsageControl,
	}
}

func (h *Handler) Init(env, appName, apiKey string) (*gin.Engine, error) {
	gin.SetMode(env)

	router := gin.Default()
	router.Use(
		gin.Recovery(),
		corsMiddleware,
	)

	// NewRelic working only release mode
	if gin.Mode() == gin.ReleaseMode {
		app, err := newrelic.NewApplication(
			newrelic.ConfigAppName(appName),
			newrelic.ConfigLicense(apiKey),
			newrelic.ConfigDistributedTracerEnabled(true),
		)
		if err != nil {
			return nil, err
		}

		router.Use(nrgin.Middleware(app))
	}

	if h.HTTPConfig.DocsEnabled {
		router.GET("/swagger/*any", func(ctx *gin.Context) {
			ctx.Header("Content-Type", "text/html; charset=utf-8")
			ctx.File("./docs/index.html")
		})
		// router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// Init router
	h.healthCheck(router)
	h.initAPI(router)

	return router, nil
}

func (h *Handler) healthCheck(router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "ok",
		})
	})
}

func (h *Handler) initAPI(router *gin.Engine) {
	handlerApiV1 := apiV1.NewApiHandler(
		h.appService,
		h.authService,
		h.collaborationService,
		h.groupService,
		h.HTTPConfig,
		h.reactionService,
		h.analytcsService,
		h.staticService,
		h.storageService,
		h.storyService,
		h.stripeService,
		h.shortService,
		h.tokenManager,
		h.userService,
		h.mauControlService,
	)
	handlerSdkV1 := sdkV1.NewSdkHandler(
		h.appService,
		h.groupService,
		h.storyService,
		h.reactionService,
		h.mauControlService,
	)

	base := router.Group("/")
	{
		api := base.Group("/api")
		{
			handlerApiV1.InitApi(api)
		}

		sdk := base.Group("/sdk")
		{
			handlerSdkV1.InitSdk(sdk)
		}
	}
}
