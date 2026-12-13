package users_transport_http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_logger "github.com/Band1t-12/Todoapp/internal/core/logger"
	core_http_request "github.com/Band1t-12/Todoapp/internal/core/transport/http/request"
	core_http_response "github.com/Band1t-12/Todoapp/internal/core/transport/http/response"
	core_http_types "github.com/Band1t-12/Todoapp/internal/core/transport/http/types"
	core_http_utils "github.com/Band1t-12/Todoapp/internal/core/transport/http/utils"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number"`
}

func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("FullName can't be null")
		}

		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 50 {
			return fmt.Errorf("`FullName must be between 3 and 50 symbols`")
		}

		if r.PhoneNumber.Set {
			if r.PhoneNumber.Value != nil {
				phoneNumberLen := len([]rune(*r.PhoneNumber.Value))
				if phoneNumberLen < 12 || phoneNumberLen > 14 {
					return fmt.Errorf("`PhoneNumber must be between 12 and 14 symbols`")
				}

				if !strings.HasPrefix(*r.FullName.Value, "+") {
					return fmt.Errorf("`PhoneNumber must starts with '+'`")
				}
			}
		}
	}

	return nil
}

type PatchUserResponse UserDTOResponse

func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	userID, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "Failed to get userID in path value")
		return
	}

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "Failed to decode and validate HTTP request")
		return
	}

	userPatch := userPatchFromRequest(request)

	userDomain, err := h.usersService.PatchUser(ctx, userID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "Failed to patch user")
		return
	}

	response := PatchUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JSONResponse(response, http.StatusOK)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.UserPatch{
		Fullname:    request.FullName.ToDomain(),
		PhoneNumber: request.PhoneNumber.ToDomain(),
	}
}
