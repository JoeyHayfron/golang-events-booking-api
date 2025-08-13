package routes

import (
	"github.com/JoeyHayfron/events-booking-api/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", handleGetEvents)
	server.GET("/events/:id", handleGetEvent)

	protectedRoutes := server.Group("/")
	// Another way to add middlewares is inline
	// protectedRoutes.POST("/events", middlewares.Authenticate,handleCreateEvent)

	protectedRoutes.Use(middlewares.Authenticate)
	protectedRoutes.POST("/events", handleCreateEvent)
	protectedRoutes.PUT("/events/:id", handleUpdateEvent)
	protectedRoutes.DELETE("/events/:id", handleDeleteEvent)
	protectedRoutes.POST("/events/:id/register", handleEventRegistration)
	protectedRoutes.DELETE("/events/:id/cancel", handleCancelEventRegistration)

	server.POST("/signup", handleUserSignUp)
	server.POST("/login", handleUserLogin)
}
