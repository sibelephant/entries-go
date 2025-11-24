package routes

import (
	"auth-app/controllers"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(incomingRoutes *gin.Engine, ctrl *controllers.Controller) {
	incomingRoutes.POST("/register", ctrl.Register)
	incomingRoutes.POST("/login", ctrl.Login)
}
