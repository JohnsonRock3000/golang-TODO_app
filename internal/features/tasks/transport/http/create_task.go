package tasks_transport_http

import (
	"net/http"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
	core_logger "github.com/JohnsonRock3000/golang-TODO_app/internal/core/logger"
	core_http_request "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/request"
	core_http_response "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/response"
)

type CreateTaskRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=100"          example:"Домашка"`
	Description *string `json:"description" validate:"omitempty,min=1,max=1000"  example:"Сделать матан до четверга"`
	AutorUserID int     `json:"author_user_id" validate:"required"                example:"5"`
}

type CreateTaskResponse TaskDTOResponse

// CreateTask    godoc
// @Summary      Создать задачу
// @Description  Создать новую задачу в системе
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        requst body CreateTaskRequest true "CreateTask тело запроса"
// @Success      201 {object} CreateTaskResponse "Задача успешно создана"
// @Failure      400 {object} core_http_response.ErrorResponse "Bad request"
// @Success      404 {object} core_http_response.ErrorResponse "Autor not found"
// @Failure      500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router       /tasks [post]
func (h *TasksHTTPHandler) CreateTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHendler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHendler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	taskDomain := domain.NewTaskUninitialized(
		request.Title,
		request.Description,
		request.AutorUserID,
	)

	taskDomain, err := h.taskService.CreateTask(ctx, taskDomain)
	if err != nil {
		responseHendler.ErrorResponse(err, "failed to create task")
		return
	}

	response := CreateTaskResponse(taskDTOFromDomain(taskDomain))

	responseHendler.JSONResponse(response, http.StatusCreated)

}
