package db // This package will handle database connections and operations for our event management API

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3" // Import the SQLite driver (the underscore means we only want to execute its init function, not use it directly)
)

var DB *sql.DB // DB is a global variable that will hold the database connection

func InitDB() { // This function will be called to initialize the database connection
	// Initialize the database connection here
	var err error
	DB, err = sql.Open("sqlite3", "api.db") // Open a connection to a SQLite database file named "api.db"
	if err != nil {
		panic("Could not connect to database ") // If there was an error connecting to the database, panic and print the error message
	}
	DB.SetMaxOpenConns(10) // Set maximum number of open connections if we have more request coming in and if we need more than 10 connections, if those above requests have to wait until a connection is available
	DB.SetMaxIdleConns(5)  // Set maximum number of idle connections

	createTables() // Call the function to create tables if they don't exist
}

func createTables() {
	// Create the users table if it doesn't exist
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
)`

	_, err := DB.Exec(createUsersTable) // Execute the SQL statement to create the users table
	if err != nil {
		panic("Could not create users table: ") // If there was an error creating the users table, panic and print the error message
	}

	// Create the events table if it doesn't exist
	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		user_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id)
)
`
	_, err = DB.Exec(createEventsTable) // Execute the SQL statement to create the events table
	if err != nil {
		panic("Could not create events table: ") // If there was an error creating the events table, panic and print the error message
	}

	createRegistrationsTable := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_id INTEGER,
		user_id INTEGER,
		FOREIGN KEY (event_id) REFERENCES events(id),
		FOREIGN KEY (user_id) REFERENCES users(id)
)`
	_, err = DB.Exec(createRegistrationsTable) // Execute the SQL statement to create the registrations table
	if err != nil {
		panic("Could not create registrations table: ") // If there was an error creating the registrations table, panic and print the error message
	}
}
