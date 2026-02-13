package models

import (
	"errors"

	"github.com/susheel7783/db"
	"github.com/susheel7783/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u User) Save() error {
	query := `
	INSERT INTO users (email, password)
	VALUES (?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()                                    // Ensure the statement is closed after we're done with it
	hashedPassword, err := utils.HashPassword(u.Password) // Hash the user's password before saving it to the database
	if err != nil {
		return err
	}

	result, err := stmt.Exec(u.Email, hashedPassword)
	if err != nil {
		return err
	}
	userId, err := result.LastInsertId() // get the ID of the newly inserted user
	u.ID = userId                        // set the ID of the user struct to the newly generated ID
	return err
}

func (u *User) ValidateCredentials() error {

	query := `SELECT id, password FROM users WHERE email = ?`
	row := db.DB.QueryRow(query, u.Email) // Query the database for a user with the given email
	var retrivedPassword string
	err := row.Scan(&u.ID, &retrivedPassword) // Scan the result into the retrivedPassword variable
	if err != nil {
		return errors.New("Credentials invalid") // If there's an error (like if the email doesn't exist), return the error
	}
	passwordIsValid := utils.CheckPasswordHash(u.Password, retrivedPassword) // Check if the provided password matches the hashed password from the database
	if !passwordIsValid {
		return errors.New("Credentials invalid") // If the password is invalid, return an error
	}
	return nil // If the credentials are valid, return nil (no error)

}
