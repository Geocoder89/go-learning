package main

import (
	"github.com/geocoder89/events-api/db"
	"github.com/geocoder89/events-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	db.InitDB()
	routes.RegisterRoutes(server)
	server.Run(":8080")


	

	

	
}


