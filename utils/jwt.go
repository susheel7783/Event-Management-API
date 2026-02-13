package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secretKey = "supersecret"

func GenerateToken(email string, userId int64) (string, error) { // Generate a JWT token with email, userId, and expiration time
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{ // Set the claims for the token
		"email":  email,
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 2).Unix(), // Set the expiration time to 2 hours from now
	})
	return token.SignedString([]byte(secretKey)) // Sign the token with the secret key and return it

}

func VerifyToken(token string) (int64, error) { // Verify the JWT token and return the claims if valid
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) { // Parse the token and provide a function to return the secret key
		_, ok := token.Method.(*jwt.SigningMethodHMAC) // Check if the signing method is HMAC
		if !ok {
			return nil, errors.New("unexpected signing method") // If the signing method is not HMAC, return an error indicating an invalid signature
		}
		return []byte(secretKey), nil // Return the secret key for verifying the token
	})
	if err != nil {
		fmt.Println("Could not parse token")          // Log the error for debugging purposes
		return 0, errors.New("Could not parse token") // If there's an error parsing the token, return the error
	}
	tokenIsValid := parsedToken.Valid // Check if the token is valid
	if !tokenIsValid {
		return 0, errors.New("Token is invalid") // If the token is not valid, return an error indicating an invalid token
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims) // Extract the claims from the token
	if !ok {
		return 0, errors.New("Invalid Token claims") // If there's an error extracting the claims, return the error
	}

	// email := claims["email"].(string) // Extract the email claim from the token
	userId := int64(claims["userId"].(float64)) // Extract the userId claim from the token
	// if email == "" || userId == 0 {
	// 	return errors.New("Invalid token claims") // If the email or userId claims are missing or invalid, return an error indicating invalid token claims
	// }
	return userId, nil // If the token is valid and the claims are valid, return the userId and nil (no error)
}
