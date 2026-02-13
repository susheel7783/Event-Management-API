package models

import (
	"time"

	"github.com/susheel7783/db"
)

type Event struct {
	ID          int64
	Name        string    `binding:"required"` // This tag tells Gin that this field is required when binding JSON data
	Description string    `binding:"required"`
	Location    string    `binding:"required"`
	DateTime    time.Time `binding:"required"`
	UserID      int64     // This field will store the ID of the user who created the event (foreign key to the users table)
}

var events = []Event{}

func (e *Event) Save() error {
	// later add it to database
	query := `
	INSERT INTO events (name, description, location, dateTime, user_id)
	VALUES (?, ?, ?, ?, ?)`

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close() // Ensure the statement is closed after we're done with it

	results, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID) // Execute the prepared statement with the event data
	if err != nil {
		return err
	}
	id, err := results.LastInsertId() // get the ID of the newly inserted event
	e.ID = id                         // set the ID of the event struct to the newly generated ID
	return err

	// events = append(events, e) // add event to the slice (our in-memory "database")

}

func GetAllEvents() ([]Event, error) {
	query := `SELECT * FROM events`
	rows, err := db.DB.Query(query) // Execute the query to get all events from the database
	if err != nil {
		return nil, err // If there's an error, return nil and the error (you might want to handle this better in a real application)
	}
	defer rows.Close() // Ensure the rows are closed after we're done with them
	var events []Event
	for rows.Next() { // Loop through the result set
		var event Event                                                                                               // Create a new Event struct to hold the data for each row
		err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID) // Scan the row data into the event struct
		if err != nil {
			return nil, err // If there's an error scanning the row, return nil and the error
		}
		events = append(events, event) // Add the event to our slice of events
	}

	return events, nil // Return the slice of events and nil for the error (indicating success)
}

func GetEventByID(id int64) (*Event, error) { // This function will get a single event by its ID
	query := `SELECT * FROM events WHERE id = ?` // SQL query to select the event with the specified ID
	row := db.DB.QueryRow(query, id)             // Execute the query to get the event with the specified ID
	var event Event
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID) // Scan the row data into the event struct
	if err != nil {
		return nil, err // If there's an error (like no event found), return nil and the error
	}
	return &event, nil // Return a pointer to the event and nil for the error (indicating success)
}

func (event Event) Update() error {
	query := `UPDATE events
	SET name = ?, description = ?, location = ?, dateTime = ?
	WHERE id = ?` // SQL query to update the event with the specified ID

	stmt, err := db.DB.Prepare(query) // Prepare the SQL statement
	if err != nil {
		return err // If there's an error preparing the statement, return the error
	}
	defer stmt.Close() // Ensure the statement is closed after we're done with it

	_, err = stmt.Exec(event.Name, event.Description, event.Location, event.DateTime, event.ID) // Execute the prepared statement with the updated event data
	return err                                                                                  // Return any error that occurs during execution (nil if successful)
}

func (event Event) Delete() error { // This function will delete an event from the database
	query := `DELETE FROM events WHERE id = ?` // SQL query to delete the event with the specified ID

	stmt, err := db.DB.Prepare(query) // Prepare the SQL statement
	if err != nil {
		return err // If there's an error preparing the statement, return the error (you might want to handle this better in a real application)
	}
	defer stmt.Close() // Ensure the statement is closed after we're done with it

	_, err = stmt.Exec(event.ID) // Execute the prepared statement with the event ID to delete it
	return err                   // If there's an error during execution, return the error (you might want to handle this better in a real application)

}

func (e Event) Register(userId int64) error {
	query := "INSERT INTO registrations (event_id, user_id) VALUES (?, ?)" // SQL query to insert a new registration record linking the user to the event
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close() // Ensure the statement is closed after we're done with it

	_, err = stmt.Exec(e.ID, userId) // Execute the prepared statement with the event ID and user ID to register the user for the event
	return err                       // Return any error that occurs during execution (nil if successful)
}

func (e Event) CancelRegistration(userId int64) error {
	query := "DELETE FROM registrations WHERE event_id = ? AND user_id = ?" // SQL query to delete the registration record linking the user to the event
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close() // Ensure the statement is closed after we're done with it

	_, err = stmt.Exec(e.ID, userId) // Execute the prepared statement with the event ID and user ID to cancel the user's registration for the event
	return err                       // Return any error that occurs during execution (nil if successful)
}
