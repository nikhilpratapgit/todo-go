package models

import "time"

type Todo struct {
	Id          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"createdAt"`
}

type TodoRequest struct {
	Title       string
	Description string
}

// key-value
type TodoList struct {
	Todos []Todo `json:"todos"`
}

// camel case (json)   firstName
// snake case (db) first_name
