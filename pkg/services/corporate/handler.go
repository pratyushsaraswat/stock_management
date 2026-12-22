package corporate

import (
	"net/http"

	"stocky/pkg/common"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router gin.IRouter) {
	router.POST("/corporate-action", h.apply)
}

func (h *Handler) apply(c *gin.Context) {
	var request Request
	if err := c.ShouldBindJSON(&request); err != nil {
		common.RespondError(c, common.BadRequest(err.Error()))
		return
	}
	if err := h.service.Apply(c.Request.Context(), request); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "corporate action applied"})
}
