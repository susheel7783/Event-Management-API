# install gin library
```bash
go get -u github.com/gin-gonic/gin
```

# install rest client extension to test api 
and create a subfolder api test and create .http file and we can test our api here
![alt text](image.png)

# install sqlite db
```bash
go get github.com/mattn/go-sqlite3
```
# install bcrypt to hash the password
```bash
go get -u golang.org/x/crypto
```
# install JWT 
```bash
go get -u github.com/golang-jwt/jwt/v5
```

# to execute this
```bash
go run .
```

As here we are using database the data will be stored here 

Preparing Statements vs Directly Executing Queries (Prepare() vs Exec()/Query())
In the previous lectures, we started sending SQL commands to the SQLite database.

And we did this by following different approaches:

DB.Exec() (when we created the tables)

Prepare() + stmt.Exec() (when we inserted data into the database)

DB.Query() (when we fetched data from the database)

Using Prepare() is 100% optional! You could send all your commands directly via Exec() or Query().

The difference between those two methods then just is whether you're fetching data from the database (=> use Query()) or your manipulating the database / data in the database (=> use Exec()).

But what's the advantage of using Prepare()?

Prepare() prepares a SQL statement - this can lead to better performance if the same statement is executed multiple times (potentially with different data for its placeholders).

This is only true, if the prepared statement is not closed (stmt.Close()) in between those executions. In that case, there wouldn't be any advantages.

And, indeed, in this application, we are calling stmt.Close() directly after calling stmt.Exec(). So here, it really wouldn't matter which approach you're using.


# for creating any event (pass bearer token generated from the created user)
```bash
POST http://localhost:8080/events
Content-Type: application/json
Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJlbWFpbCI6InRlc3QyQGV4YW1wbGUuY29tIiwiZXhwIjoxNzcxMDE3MzYxLCJ1c2VySWQiOjB9.le4P5eXDPd8EO9zYg8CsMWeujbokNs0E2NUv-5M_R10

{
    "name": "Test Event 2",
    "description":"Another Test Event",
    "location": "A Test Location",
    "dateTime": "2026-02-01T15:30:00Z"
}
```
