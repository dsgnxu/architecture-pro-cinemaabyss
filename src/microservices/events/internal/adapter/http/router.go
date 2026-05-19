package http

import (
	"github.com/cinemaabyss/microservices/events/internal/domain"
	"github.com/gin-gonic/gin"
)

func NewRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())

	router.GET("/api/events/health", handler.Health)
	router.POST("/api/events/movie", bindAndPublish[domain.MoviePayload](handler))
	router.POST("/api/events/user", bindAndPublish[domain.UserPayload](handler))
	router.POST("/api/events/payment", bindAndPublish[domain.PaymentPayload](handler))

	return router
}
