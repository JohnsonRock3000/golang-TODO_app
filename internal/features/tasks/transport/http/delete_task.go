package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/JohnsonRock3000/golang-TODO_app/internal/core/logger"
	core_http_request "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/request"
	core_http_response "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/response"
)

// DeleteTask    godoc
// @Summary      Удалить задачу
// @Description  Удалить задачу в системе по её ID
// @Tags         tasks
// @Param        id path int true "ID удалённой задачи"
// @Success      204 "Успешное удаление задачи"
// @Failure      400 {object} core_http_response.ErrorResponse "Bad request"
// @Success      404 {object} core_http_response.ErrorResponse "Autor not found"
// @Failure      500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router       /tasks/{id} [delete]
func (h *TasksHTTPHandler) DeleteTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHendler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHendler.ErrorResponse(
			err,
			"failed to get taskID path value",
		)
		return
	}

	if err := h.taskService.DeleteTask(ctx, taskID); err != nil {
		responseHendler.ErrorResponse(
			err,
			"failed to delete task",
		)
		return
	}

	responseHendler.NoContentResponse()
}
