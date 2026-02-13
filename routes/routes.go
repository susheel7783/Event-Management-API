package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/susheel7783/middlewares"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    //GET, POST, PUT, PATCH, DELETE are the HTTP methods, when a GET request is made to /events, the getEvents function will be called
	server.GET("/events/:id", getEvent) // When a GET request is made to /events/:id (where :id is a placeholder for the event ID), the getEvent function will be called (events/1, events/2, etc.)
	// server.POST("/events", createEvent)       // When a POST request is made to /events, the createEvent function will be called
	// server.POST("/events", middlewares.Authenticate, createEvent) // When a POST request is made to /events, the Authenticate middleware will be called first to check for a valid JWT token, and if authentication is successful, the createEvent function will be called to handle the request
	// server.PUT("/events/:id", updateEvent)                        // When a PUT request is made to /events/:id, the updateEvent function will be called
	// server.DELETE("/events/:id", deleteEvent)                     // When a DELETE request is made to /events/:id, the deleteEvent function will be called
	authenticated := server.Group("/")                               // Create a new route group that applies the Authenticate middleware to all routes within the group (this means that any route defined within this group will require authentication)
	authenticated.Use(middlewares.Authenticate)                      // Apply the Authenticate middleware to the route group
	authenticated.POST("/events", createEvent)                       // Define the POST /events route within the authenticated route group, so that it requires authentication to access
	authenticated.PUT("/events/:id", updateEvent)                    // Define the PUT /events/:id route within the authenticated route group, so that it requires authentication to access
	authenticated.DELETE("/events/:id", deleteEvent)                 // Define the DELETE /events/:id route within the authenticated route group, so that it requires authentication to access
	authenticated.POST("/events/:id/register", registerForEvent)     // Define the POST /events/:id/register route within the authenticated route group, so that it requires authentication to access (this route will handle event registration for authenticated users)
	authenticated.DELETE("/events/:id/register", cancelRegistration) // Define the DELETE /events/:id/register route within the authenticated route group, so that it requires authentication to access (this route will handle event unregistration for authenticated users)
	server.POST("/signup", signup)                                   // When a POST request is made to /signup, the signup function will be called
	server.POST("/login", login)                                     // When a POST request is made to /login, the login function will be called
}
