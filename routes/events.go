package routes

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/JoeyHayfron/events-booking-api/models"
	"github.com/gin-gonic/gin"
)

func handleGetEvents(context *gin.Context) {
	events, err := models.GetEvents()

	if err != nil {
		fmt.Println(err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Error occurred on the server try again."})
		return
	}
	if events == nil {
		events = []models.Event{}
	}
	context.JSON(http.StatusOK, events)
}

func handleCreateEvent(context *gin.Context) {
	var event models.Event
	err := context.ShouldBindBodyWithJSON(&event)

	if err != nil {
		fmt.Println(err)
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request body"})
		return
	}
	userId := context.GetInt64("userId")
	event.UserID = userId
	event.Save()
	context.JSON(http.StatusCreated, gin.H{
		"message": "Event created", "event": event,
	})
}

func handleGetEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse the id"})
		return
	}

	event, err := models.GetEventById(eventId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred please try again"})
		return
	}

	context.JSON(http.StatusOK, event)
}

func handleUpdateEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse the id"})
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event data"})
		return
	}

	userId := context.GetInt64("userId")
	updatedEvent.ID = eventId

	if updatedEvent.UserID != userId {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized to update event"})
		return
	}

	err = updatedEvent.UpdateEvent()
	if err != nil {
		fmt.Println(err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred on the server please try again"})
		return
	}
	context.JSON(http.StatusInternalServerError, gin.H{"message": "Event was updated successfully."})
}

func handleDeleteEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse the id"})
		return
	}

	userId := context.GetInt64("userId")
	event, err := models.GetEventById(eventId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred please try again"})
		return
	}

	if event.UserID != userId {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized to delete event"})
		return
	}

	err = event.DeleteEvent()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete event"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully"})

}
