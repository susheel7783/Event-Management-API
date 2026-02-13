package routes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/susheel7783/models"
)

func getEvents(context *gin.Context) {
	events, err := models.GetAllEvents() // Get all events from the database
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch events. Please try again later."})
		return
	}
	// context.JSON(http.StatusOK, gin.H{"message": "Hello"}) //it can be JSON,HTML, XML, YAML any format
	context.JSON(http.StatusOK, events) // Send the list of events back to the client as JSON
}

func getEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64) // Convert the ID from the URL parameter to an integer (we expect the ID to be an integer, so we parse it from the string format in the URL) 10 means we want to parse it as a base 10 number, and 64 means we want to parse it as a 64-bit integer
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event ID"}) // If there's an error parsing the ID (like if it's not a valid number), return a 400 error with a message
		return
	}
	event, err := models.GetEventByID(eventId) // Get the event with the specified ID from the database
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Event not found"}) // If there's an error fetching the event (like if it doesn't exist), return a 500 error with a message
		return
	}
	context.JSON(http.StatusOK, event) // Send the event back to the client as JSON
}

func createEvent(context *gin.Context) { // This function will handle the creation of a new event
	// First, we need to authenticate the user making the request to ensure they are authorized to create an event. We will do this by checking for a JWT token in the Authorization header of the request and verifying it.
	//and put this commented code in middleware/auth.go and use it as middleware for the routes that require authentication

	// token := context.Request.Header.Get("Authorization") // Get the JWT token from the Authorization header of the request
	// if token == "" {
	// 	context.JSON(http.StatusUnauthorized, gin.H{"message": "Not authorized"}) // If there's no token provided, return a 401 error with a message
	// 	return
	// }

	// userId, err := utils.VerifyToken(token) // Verify the JWT token and return an error if it's invalid
	// if err != nil {
	// 	context.JSON(http.StatusUnauthorized, gin.H{"message": "Not authorized"}) // If the token is invalid, return a 401 error with a message
	// 	return
	// }

	var event models.Event
	err := context.ShouldBindJSON(&event) //bind the JSON body to the event struct
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data"})
		return
	}

	userId := context.GetInt64("userId") // Get the userId from the context (this was set in the authentication middleware after verifying the token)
	event.UserID = userId                // Set the UserID of the event to the userId extracted from the token (this associates the event with the authenticated user)
	err = event.Save()                   // Save the event to the database
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save event. Please try again later."})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "Event created successfully", "event": event})
}

func updateEvent(context *gin.Context) {
	// This function will handle the updating of an existing event
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64) // Convert the ID from the URL parameter to an integer
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event ID"})
		return
	}

	userId := context.GetInt64("userId")       // Get the userId from the context (this was set in the authentication middleware after verifying the token)
	event, err := models.GetEventByID(eventId) // Get the event with the specified ID from the database
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Event not found"})
		return
	}
	if event.UserID != userId { // Check if the userId associated with the event matches the userId from the token (this ensures that only the creator of the event can update it)
		context.JSON(http.StatusUnauthorized, gin.H{"message": "You are not authorized to update this event"}) // If the userId doesn't match, return a 403 error with a message
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent) // Bind the JSON body to the updatedEvent struct
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data"})
		return
	}
	updatedEvent.ID = eventId   // Set the ID of the updatedEvent struct to the ID from the URL parameter
	err = updatedEvent.Update() // Update the event in the database (you would need to implement this method in your models)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update event. Please try again later."})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event updated successfully!"})
}

func deleteEvent(context *gin.Context) {
	// This function will handle the deletion of an existing event
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64) // Convert the ID from the URL parameter to an integer
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event ID"})
		return
	}
	userId := context.GetInt64("userId")       // Get the userId from the context (this was set in the authentication middleware after verifying the token)
	event, err := models.GetEventByID(eventId) // Delete the event with the specified ID from the database (you would need to implement this method in your models)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch the event"})
		return
	}
	if event.UserID != userId { // Check if the userId associated with the event matches the userId from the token (this ensures that only the creator of the event can update it)
		context.JSON(http.StatusUnauthorized, gin.H{"message": "You are not authorized to delete this event"}) // If the userId doesn't match, return a 403 error with a message
		return
	}

	err = event.Delete() // Delete the event from the database (you would need to implement this method in your models)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete the event"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully!"})
}
