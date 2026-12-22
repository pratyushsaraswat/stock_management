package portfolio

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
	router.GET("/portfolio/:userId", h.portfolio)
	router.GET("/stats/:userId", h.stats)
	router.GET("/historical-inr/:userId", h.history)
}

func (h *Handler) portfolio(c *gin.Context) {
	portfolio, err := h.service.Portfolio(c.Request.Context(), c.Param("userId"))
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, portfolio)
}

func (h *Handler) stats(c *gin.Context) {
	stats, err := h.service.Stats(c.Request.Context(), c.Param("userId"))
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *Handler) history(c *gin.Context) {
	userID := c.Param("userId")
	values, err := h.service.History(c.Request.Context(), userID)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"userId": userID, "history": values})
}
