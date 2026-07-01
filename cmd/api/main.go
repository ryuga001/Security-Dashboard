package main

import (
	"log"
	"server/internal/config"
	"server/internal/handlers"
	"server/internal/repository"
	"server/internal/routes"
	"server/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()
	cfg := config.LoadConfig()
	db := config.InitDB(cfg)
	port := ":" + cfg.Port

	eventRepo := repository.NewEventRepository(db)
	eventService := services.NewEventService(eventRepo)
	eventHandler := handlers.NewEventHandler(eventService)

	policyRepo := repository.NewPolicyRepository(db)
	policyService := services.NewPolicyService(policyRepo)
	policyHandler := handlers.NewPolicyHandler(policyService)

	routes.RegisterRoutes(router, eventHandler, policyHandler)
	if err := router.Run(port); err != nil {
		log.Fatal(err)
	}
}
