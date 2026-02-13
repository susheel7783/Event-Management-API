package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/susheel7783/models"
	"github.com/susheel7783/utils"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user) // Bind the JSON body of the request to the user struct
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data"}) // If there's an error parsing the request data, return a 400 error with a message
		return
	}
	err = user.Save() // Save the user to the database
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save user. "}) // If there's an error saving the user (like if the email is already taken), return a 500 error with a message
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "User created successfully"}) // If the user was created successfully, return a 201 status with a success message and the user data
}

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user) // Bind the JSON body of the request to the user struct
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request data"}) // If there's an error parsing the request data, return a 400 error with a message
		return
	}
	err = user.ValidateCredentials() // Authenticate the user and get a JWT token if successful
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Could not authenticate user"}) // If authentication fails (like if the email doesn't exist or the password is incorrect), return a 401 error with a message
		return
	}

	token, err := utils.GenerateToken(user.Email, user.ID) // Generate a JWT token for the authenticated user

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token"}) // If there's an error generating the token, return a 500 error with a message
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Logged in successfully", "token": token}) // If authentication is successful, return a 200 status with a success message and the token
}
