package tasks_transport_http

import (
	"net/http"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_logger "github.com/Band1t-12/Todoapp/internal/core/logger"
	core_http_request "github.com/Band1t-12/Todoapp/internal/core/transport/http/request"
	core_http_response "github.com/Band1t-12/Todoapp/internal/core/transport/http/response"
)

type CreateTaskRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=50"`
	Description *string `json:"description" validate:"omitempty,min=1,max=500"`
	AuthorID    int     `json:"author_id" validate:"required"`
}

type CreateTaskResponse TaskDTOResponse

func (h *TasksHTTPHandler) CreateTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	var request CreateTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "Failed to decode and validate HTTP request")
		return
	}

	taskDomain := domainFromDTO(request)

	taskDomain, err := h.tasksService.CreateTask(ctx, taskDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "Failed to create task")
		return
	}

	response := CreateTaskResponse(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto CreateTaskRequest) domain.Task {
	return domain.NewTaskUninitialized(
		dto.Title,
		dto.Description,
		dto.AuthorID,
	)
}
