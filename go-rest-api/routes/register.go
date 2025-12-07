package routes

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/geocoder89/events-api/models"
	"github.com/gin-gonic/gin"
)


func registerUser(context *gin.Context){
	userId:= context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"),10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id"})
	}

	event, err := models.GetEventById(eventId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event"})
		return 
	}


	err = event.Register(userId)

	if err != nil {
		context.JSON(http.StatusInternalServerError,  gin.H{"message": "Could not register user for event"})
		fmt.Println(err)
		return 
	}


	context.JSON(http.StatusCreated, gin.H{"message": "Successfully registered for event."})


}


func cancelUserRegistration(context *gin.Context){
	userId:= context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"),10, 64)

	var event models.Event

	event.ID = eventId

	err = event.CancelUserRegistration(userId)


		if err != nil {
		context.JSON(http.StatusInternalServerError,  gin.H{"message": "Could not cancel registration for event"})
		fmt.Println(err)
		return 
	}


		context.JSON(http.StatusOK, gin.H{"message": "Cancelled."})

}