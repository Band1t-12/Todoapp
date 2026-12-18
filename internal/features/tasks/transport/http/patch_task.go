package tasks_transport_http

import (
	"fmt"
	"net/http"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_logger "github.com/Band1t-12/Todoapp/internal/core/logger"
	core_http_request "github.com/Band1t-12/Todoapp/internal/core/transport/http/request"
	core_http_response "github.com/Band1t-12/Todoapp/internal/core/transport/http/response"
	core_http_types "github.com/Band1t-12/Todoapp/internal/core/transport/http/types"
)

type PatchTaskRequest struct {
	Title       core_http_types.Nullable[string] `json:"title"`
	Description core_http_types.Nullable[string] `json:"description"`
	Completed   core_http_types.Nullable[bool]   `json:"completed"`
}

type PatchTaskResponse TaskDTOResponse

func (r *PatchTaskRequest) Validate() error {
	if r.Title.Set == true {
		if r.Title.Value == nil {
			return fmt.Errorf("Title can't be null")
		}

		titleLength := len([]rune(*r.Title.Value))
		if titleLength < 1 || titleLength > 50 {
			return fmt.Errorf("Title must be between 1 and 50 symbols")
		}
	}

	if r.Description.Set == true {
		if r.Description.Value != nil {
			descriptionLength := len([]rune(*r.Description.Value))
			if descriptionLength < 1 || descriptionLength > 500 {
				return fmt.Errorf("Description must be between 1 and 500 symbols")
			}
		}
	}

	if r.Completed.Set == true {
		if r.Completed.Value == nil {
			return fmt.Errorf("Completed can't be null")
		}
	}

	return nil
}

func (h *TasksHTTPHandler) PatchTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "Failed to get 'taskID' in path value")
		return
	}

	var request PatchTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "Failed to decode and validate request")
	}

	taskPatch := taskPatchFromRequest(request)

	taskDomain, err := h.tasksService.PatchTask(ctx, taskID, taskPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "Failed to patch task")
		return
	}

	response := PatchTaskResponse(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func taskPatchFromRequest(request PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		request.Title.ToDomain(),
		request.Description.ToDomain(),
		request.Completed.ToDomain(),
	)
}
