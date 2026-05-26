package http

import (
	"errors"
	"net/http"

	"github.com/cinemaabyss/microservices/events/internal/domain"
	"github.com/cinemaabyss/microservices/events/internal/usecase"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	factory domain.EventFactory
	publish *usecase.PublishService
}

func NewHandler(factory domain.EventFactory, publish *usecase.PublishService) *Handler {
	return &Handler{factory: factory, publish: publish}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": true})
}

func bindAndPublish[P domain.EventSpec](h *Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload P
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		event, err := h.factory.NewEvent(payload)
		if err != nil {
			h.writeError(c, err)
			return
		}

		h.respondPublished(c, event)
	}
}

func (h *Handler) respondPublished(c *gin.Context, event domain.Event) {
	result, err := h.publish.Publish(c.Request.Context(), event)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toEventResponse(result))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidMovieEvent),
		errors.Is(err, domain.ErrInvalidUserEvent),
		errors.Is(err, domain.ErrInvalidPaymentEvent):
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, errorResponse{Error: err.Error()})
	}
}
