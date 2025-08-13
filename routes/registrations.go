package routes

import (
	"net/http"
	"strconv"

	"github.com/JoeyHayfron/events-booking-api/models"
	"github.com/gin-gonic/gin"
)

func handleEventRegistration(context *gin.Context) {
	userId := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id"})
		return
	}

	event, err := models.GetEventById(eventId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not retrieve event"})
		return
	}

	err = event.RegisterForEvent(userId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not register for event"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "Registered!!!"})
}

func handleCancelEventRegistration(context *gin.Context) {
	userId := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id"})
		return
	}
	var event models.Event
	event.ID = eventId

	err = event.CancelEventRegistration(userId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not cancel event"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Cancelled!!!"})

}
