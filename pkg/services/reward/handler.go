package reward

import (
	"net/http"
	"strconv"

	"stocky/pkg/common"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router gin.IRouter) {
	router.POST("/reward", h.create)
	router.POST("/reward/:id/reverse", h.reverse)
	router.GET("/today-stocks/:userId", h.today)
}

func (h *Handler) create(c *gin.Context) {
	var request CreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		common.RespondError(c, common.BadRequest(err.Error()))
		return
	}
	logrus.Infof("Received reward creation request: %+v", request)
	reward, created, err := h.service.Create(c.Request.Context(), request)
	if err != nil {
		logrus.WithError(err).Error("Failed to create reward")
		common.RespondError(c, err)
		return
	}
	logrus.Infof("Reward created successfully: %+v, created: %v", reward, created)
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, reward)
}

func (h *Handler) reverse(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, common.BadRequest("invalid reward id"))
		return
	}
	if err := h.service.Reverse(c.Request.Context(), id); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "reward reversed"})
}

func (h *Handler) today(c *gin.Context) {
	userID := c.Param("userId")
	rewards, err := h.service.Today(c.Request.Context(), userID)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"userId": userID, "rewards": rewards})
}
