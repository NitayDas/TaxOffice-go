package main

import (
	"backend/routes"
	"backend/utils"
	"backend/models/people"
	"backend/models"

	"github.com/gin-gonic/gin"
)

func main() {
	utils.ConnectDB()
	
	utils.DB.AutoMigrate(
		&models.User{},
		&people.Employee{},
		&people.VIP{},
	)

	r := gin.Default()
	routes.AuthRoutes(r)
	r.Run(":8081")	
}