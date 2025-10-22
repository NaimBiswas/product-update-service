package handlers

import (
	"net/http"

	"NaimBiswas/pus/internal/api/responses"
	"NaimBiswas/pus/internal/domain/interfaces"
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/pkg/logger"

	"github.com/gin-gonic/gin"
)

// EventsHandler handles event-related requests
type EventsHandler struct {
	service interfaces.ProductService
	logger  logger.Logger
}

// NewEventsHandler creates a new events handler
func NewEventsHandler(service interfaces.ProductService, logger logger.Logger) *EventsHandler {
	return &EventsHandler{
		service: service,
		logger:  logger,
	}
}

// CreateEvent handles POST /events
func (h *EventsHandler) CreateEvent(c *gin.Context) {
	var event models.ProductEvent
	
	if err := c.ShouldBindJSON(&event); err != nil {
		h.logger.Warn("Invalid event payload", "error", err)
		responses.Error(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := h.service.ProcessEvent(event); err != nil {
		h.logger.Error("Failed to process event", "product_id", event.ProductID, "error", err)
		responses.Error(c, http.StatusInternalServerError, "Failed to process event")
		return
	}

	responses.Success(c, http.StatusAccepted, "Event Created successfully", event)
}