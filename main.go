package main

import (
	"backend/handlers"
	"backend/utils"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		utils.RespondJSON(w, http.StatusOK, struct {
			Message string `json:"message"`
		}{"server is running"})
	})

	r.Get("/todo", handlers.GetAllTodos)
	r.Post("/todo", handlers.CreateTodo)

	// 3 API's
	// 1. get a single todo based on id
	// 2. update a todo
	// 3. delete a todo based on id

	fmt.Println("Listening on port 8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Printf("failed to listen on port 8080: %v", err)
	}
}
