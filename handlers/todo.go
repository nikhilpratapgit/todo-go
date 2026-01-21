package handlers

import (
	"backend/models"
	"backend/store"
	"backend/utils"
	"net/http"
	"time"
)

func GetAllTodos(w http.ResponseWriter, r *http.Request) {
	var todoList models.TodoList
	todoList.Todos = store.Todos

	utils.RespondJSON(w, http.StatusOK, todoList)
}

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var body models.Todo

	if err := utils.ParseBody(r.Body, &body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "failed to parse body")
	}

	body.Id = len(store.Todos) + 1
	body.Completed = false
	body.CreatedAt = time.Now()

	store.Todos = append(store.Todos, body)

	utils.RespondJSON(w, http.StatusCreated, nil)
}
