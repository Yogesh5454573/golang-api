package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"golang-api/database"
	"golang-api/models"
)

func CreateUser(c *gin.Context) {
	var users models.Users
	if err := c.ShouldBindJSON(&users); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&users)
	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "User created successfully",
		"data": gin.H{
			"id":    users.ID,
			"name":  users.Name,
			"email": users.Email,
			"password": users.Password,
		},
	})
}

func GetUsers(c *gin.Context) {
	var users []models.Users
	database.DB.Find(&users)
	c.JSON(http.StatusOK, users)
}
