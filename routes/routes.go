package routes

import (
	"github.com/ADEMOLA200/hng-stage-zero/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	profileHandler := handlers.NewProfileHandler()

	router.GET("/me", profileHandler.GetProfile)
}
