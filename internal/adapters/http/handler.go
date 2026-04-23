package http

import (
	"net/http"

	"notification-service/internal/application"
	"notification-service/internal/domain"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	sendUC *application.SendNotificationUseCase
}

func NewHandler(sendUC *application.SendNotificationUseCase) *Handler {
	return &Handler{sendUC: sendUC}
}

type CreateNotificationRequest struct {
	UserID  string `json:"user_id" binding:"required"`
	Channel string `json:"channel" binding:"required"`
	Subject string `json:"subject"`
	Content string `json:"content" binding:"required"`
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/notifications", h.createNotification)
}

func (h *Handler) createNotification(c *gin.Context) {
	var req CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	n := domain.NewNotification(
		domain.UserID(req.UserID),
		domain.Channel(req.Channel),
		req.Subject,
		req.Content,
	)

	if err := h.sendUC.Execute(c.Request.Context(), n); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"id":     n.ID,
		"status": n.Status,
	})
}
