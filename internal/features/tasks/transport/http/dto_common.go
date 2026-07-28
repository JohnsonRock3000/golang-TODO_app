package tasks_transport_http

import (
	"time"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
)

type TaskDTOResponse struct {
	ID          int        `json:"id"            example:"15"`
	Version     int        `json:"version"       example:"3"`
	Title       string     `json:"title"         example:"Домашка"`
	Description *string    `json:"description"   example:"Сделать матан до четверга"`
	Completed   bool       `json:"completed"     example:"false"`
	CreatedAt   time.Time  `json:"created_at"    example:"2026-02-26T10:30:00Z"`
	CompletedAt *time.Time `json:"complete_at"   example:"null"`
	AutorUserID int        `json:"author_user_id" example:"5"`
}

func taskDTOFromDomain(task domain.Task) TaskDTOResponse {
	return TaskDTOResponse{
		ID:          task.ID,
		Version:     task.Version,
		Title:       task.Title,
		Description: task.Description,
		Completed:   task.Completed,
		CreatedAt:   task.CreatedAt,
		CompletedAt: task.CompletedAt,
		AutorUserID: task.AutorUserID,
	}
}

func tasksDTOFromDomains(tasks []domain.Task) []TaskDTOResponse {
	dtos := make([]TaskDTOResponse, len(tasks))

	for i, task := range tasks {
		dtos[i] = taskDTOFromDomain(task)
	}

	return dtos
}
