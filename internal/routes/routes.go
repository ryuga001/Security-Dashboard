package routes

import (
	"server/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, eventHandler *handlers.EventHandler, policyHandler *handlers.PolicyHandler) {

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// POLICIES
	router.POST("/policies", policyHandler.CreatePolicy)
	router.GET("/policies", policyHandler.GetPolicies)

	router.POST("/events", eventHandler.CreateEvent)
}
