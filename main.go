package main

import (
	"github.com/JoeyHayfron/events-booking-api/db"
	"github.com/JoeyHayfron/events-booking-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	server.Run(":8080")
}
