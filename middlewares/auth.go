package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/susheel7783/utils"
)

func Authenticate(context *gin.Context) {
	token := context.Request.Header.Get("Authorization") // Get the JWT token from the Authorization header of the request

	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."}) // If there's no token provided, return a 401 error with a message and abort the request (this prevents the request from reaching the actual route handler)
		return
	}

	userId, err := utils.VerifyToken(token) // Verify the JWT token and return an error if it's invalid

	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."})
		return
	}

	context.Set("userId", userId) // Store the userId in the context so that it can be accessed in the handlers for the protected routes
	context.Next()                // Call the next handler in the chain (the actual route handler) if authentication is successful
}
