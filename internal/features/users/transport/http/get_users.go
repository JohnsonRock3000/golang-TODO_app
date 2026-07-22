package users_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/JohnsonRock3000/golang-TODO_app/internal/core/logger"
	core_http_response "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/response"
	core_http_utils "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/utils"
)

type GetUsersResponse []UserDTOResponse

func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	responeHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	limit, offset, err := getLimitIffsetQueryParams(r)
	if err != nil {
		responeHandler.ErrorResponse(err, "failed to get 'limit/offset' query param")
		return
	}

	userDomains, err := h.usersService.GetUsers(ctx, limit, offset)
	if err != nil {
		responeHandler.ErrorResponse(err, "failed to get users")
	}

	response := GetUsersResponse(usersDTOFromDomains(userDomains))

	responeHandler.JSONResponse(response, http.StatusOK)
}

func getLimitIffsetQueryParams(r *http.Request) (*int, *int, error) {
	limit, err := core_http_utils.GetIntQueryParam(r, "limit")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_utils.GetIntQueryParam(r, "offset")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return limit, offset, nil

}
