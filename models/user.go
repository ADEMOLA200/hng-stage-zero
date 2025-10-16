package models

// User represents user information
type User struct {
    Email string `json:"email"`
    Name  string `json:"name"`
    Stack string `json:"stack"`
}
