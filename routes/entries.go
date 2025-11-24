package routes

import (
	"auth-app/controllers"
	"auth-app/middleware"

	"github.com/gin-gonic/gin"
)

func EntryRoutes(incomingRoutes *gin.Engine, ctrl *controllers.Controller) {
	protected := incomingRoutes.Group("/entries")
	protected.Use(middleware.AuthMiddleware(ctrl.Cfg.JWTSecret))
	{
		protected.POST("/", ctrl.CreateEntry)
		protected.GET("/", ctrl.GetEntries)
		protected.GET("/:id", ctrl.GetEntry)
		protected.PUT("/:id", ctrl.UpdateEntry)
		protected.DELETE("/:id", ctrl.DeleteEntry)
	}
}
