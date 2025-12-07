package routes

import (
	"github.com/geocoder89/events-api/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	// Get event routes
	server.GET("/events", GetEvents)
	server.GET("/event/:id", GetSingleEventById)

	// authenticated with middleware routes
	authenticated := server.Group("/")
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", CreateEvents)
	authenticated.PUT("event/:id", updateSingleEventById)
	authenticated.DELETE("event/:id", deleteSingleEventById)
	authenticated.POST("/events/:id/register",registerUser)
	authenticated.DELETE("/events/:id/register", cancelUserRegistration)
 
	// sign up routes
	server.POST("/signup", signup)
	server.POST("/login", login)

}
