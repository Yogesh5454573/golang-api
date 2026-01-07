package main

import (
	"github.com/gin-gonic/gin"
	"golang-api/database"
	"golang-api/models"
	"golang-api/routes"
)

func main() {
	router := gin.Default()

	database.ConnectDB()
	database.DB.AutoMigrate(&models.Users{})

	routes.SetupRoutes(router)

	router.Run(":8080")
}
