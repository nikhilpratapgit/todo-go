package store

import (
	"backend/models"
	"time"
)

var Todos = []models.Todo{
	{
		Id:          1,
		Title:       "Learn Go",
		Description: "Complete Go basics",
		Completed:   false,
		CreatedAt:   time.Now(),
	},
	{
		Id:          2,
		Title:       "Build API",
		Description: "Build Todo API using Chi",
		Completed:   false,
		CreatedAt:   time.Now(),
	},
	{
		Id:          3,
		Title:       "Deploy App",
		Description: "Deploy Go server",
		Completed:   true,
		CreatedAt:   time.Now(),
	},
}
