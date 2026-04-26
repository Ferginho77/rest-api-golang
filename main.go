package main

import (
	"pintu-api/config"
	"pintu-api/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
config.ConnectDatabase()

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/doors", handlers.GetDoorStatus)
	r.POST("/doors/:id", handlers.UpdateDoorStatus)
	r.Run(":8080")
}
