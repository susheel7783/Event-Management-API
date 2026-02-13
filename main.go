package main

import (
	"github.com/gin-gonic/gin"
	"github.com/susheel7783/db"
	"github.com/susheel7783/routes"
)

func main() {
	db.InitDB() // Initialize the database connection

	server := gin.Default()       // Create a new Gin server instance with default middleware (like logging and recovery)
	routes.RegisterRoutes(server) // Register the routes for our API (this will set up the endpoints and their corresponding handler functions)
	server.Run(":8080")           // Start the server on port 8080
}
