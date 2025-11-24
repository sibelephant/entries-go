package main

import (
	"auth-app/config"
	"auth-app/controllers"
	"auth-app/database"
	"auth-app/routes"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	db := database.Connect(cfg.DatabaseURL)
	database.Migrate(db)

	ctrl := controllers.NewController(db, cfg)

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	routes.AuthRoutes(r, ctrl)
	routes.EntryRoutes(r, ctrl)

	r.Run(":" + cfg.Port)
}
