package v1

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/service"
)

type Handler struct {
	appService      service.App
	groupService    service.Group
	storyService    service.Story
	reactionService service.Reaction
	controlService  service.UsageControl
}

func NewSdkHandler(
	appService service.App,
	groupService service.Group,
	storyService service.Story,
	reactionService service.Reaction,
	controlService service.UsageControl,
) *Handler {
	return &Handler{
		appService:      appService,
		groupService:    groupService,
		storyService:    storyService,
		reactionService: reactionService,
		controlService:  controlService,
	}
}

func (h *Handler) InitSdk(sdk *gin.RouterGroup) {
	v1 := sdk.Group("/v1", h.sdkIdentity)
	{
		h.appRoutesInit(v1)
		h.groupRoutesInit(v1)
		h.storyRoutesInit(v1)
		h.reactionRoutesInit(v1)
	}
}
