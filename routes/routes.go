package routes

import (
	"github.com/gin-gonic/gin"
	"golang-api/controllers"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/users", controllers.CreateUser)
		api.GET("/users", controllers.GetUsers)
	}
}
