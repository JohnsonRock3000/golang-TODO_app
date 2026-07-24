package tasks_transport_http

import (
	"fmt"
	"net/http"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
	core_logger "github.com/JohnsonRock3000/golang-TODO_app/internal/core/logger"
	core_http_request "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/request"
	core_http_response "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/response"
	core_http_types "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/types"
)

type PatchTaskRequest struct {
	Title       core_http_types.Nullible[string] `json:"title"`
	Description core_http_types.Nullible[string] `json:"description"`
	Completed   core_http_types.Nullible[bool]   `json:"completed"`
}

func (r *PatchTaskRequest) Validate() error {
	if r.Title.Set {
		if r.Title.Value == nil {
			return fmt.Errorf("'title' can't be NULL")
		}

		titleLen := len([]rune(*r.Title.Value))
		if titleLen < 1 || titleLen > 100 {
			return fmt.Errorf("'title' must be between 1 and 100 simbols")
		}
	}

	if r.Description.Set {
		// if value provided (not null) - validate length
		if r.Description.Value != nil {
			descriptionLen := len([]rune(*r.Description.Value))
			if descriptionLen < 1 || descriptionLen > 1000 {
				return fmt.Errorf("'description' must be between 1 and 1000 simbols")
			}
		}
	}

	if r.Completed.Set {
		if r.Completed.Value == nil {
			return fmt.Errorf("'Comleted' can't be NULL")
		}
	}

	return nil
}

type PatchUserResponse TaskDTOResponse

func (h *TasksHTTPHandler) PatchTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandlet := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandlet.ErrorResponse(
			err, "failed to get taskID path value",
		)

		return
	}

	var request PatchTaskRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandlet.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)
		return
	}

	taskPatch := taskPatchFromRequest(request)

	taskDomain, err := h.taskService.PatchTask(ctx, taskID, taskPatch)
	if err != nil {
		responseHandlet.ErrorResponse(
			err,
			"failed to patch task",
		)
		return
	}

	response := PatchUserResponse(taskDTOFromDomain(taskDomain))

	responseHandlet.JSONResponse(response, http.StatusOK)

}

func taskPatchFromRequest(request PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		request.Title.ToDomain(),
		request.Description.ToDomain(),
		request.Completed.ToDomain(),
	)
}
