package main

import (
	"log"
	"server/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	routes.RegisterRoutes(router)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
