package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	// Implement your password hashing logic here (e.g., using bcrypt)
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14) // Generate a hashed password with a cost of 14
	return string(bytes), err
}

func CheckPasswordHash(password, HashPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(HashPassword), []byte(password))
	return err == nil
}
