package users_transport_http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
	core_logger "github.com/JohnsonRock3000/golang-TODO_app/internal/core/logger"
	core_http_request "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/request"
	core_http_response "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/response"
	core_http_types "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/types"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullible[string] `json:"full_name"     swaggertype:"string" example:"Ivan Ivanich"`
	PhoneNumber core_http_types.Nullible[string] `json:"phone_number"  swaggertype:"string" example:"+71112223344"`
}

func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("'FullName' can't be NULL")
		}

		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 100 {
			return fmt.Errorf("'FullName' must be between 3 and 100 symbols")
		}

	}

	if r.PhoneNumber.Set {
		if r.PhoneNumber.Value != nil {
			PhoneNumberLen := len([]rune(*r.PhoneNumber.Value))
			if PhoneNumberLen < 10 || PhoneNumberLen > 15 {
				return fmt.Errorf("'PhoneNumber' must be between 10 and 15 symbols")
			}

			if !strings.HasPrefix(*r.PhoneNumber.Value, "+") {
				return fmt.Errorf("'PhoneNumber' must start with '+' symbol")
			}

		}

	}

	return nil
}

type PatchUserResponse UserDTOResponse

// PatchUser     godoc
// @Summary      Изменение пользователя
// @Description  Изменение информации о уже существующем полльзователе
// @Description  ### Логика обновления полей(Three-state logic):
// @Description  1. **Поле не передано:** `phone_number` игнорируется, значение в БД не меняется
// @Description  2. **Явно передано значение:** "phone_number":"+78889996655" - устанавлевает новый номер телефона в БД
// @Description  3. **Передан null:** "phone_number":"null" - очищает поле в БД(set to null)
// @Description  4. **Ограничения:** 'full_name' не может быть null
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id path int true "id изменяемого пользователя"
// @Param        request body PatchUserRequest true "PatchUser тело запроса"
// @Success      204 {object} GetUsersResponse "Пользователи получены успешно"
// @Failure      400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure      404 {object} core_http_response.ErrorResponse "User not found"
// @Failure      409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure      500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router       /users/{id} [patch]
func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user id path value")
		return
	}

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decod and validate HTTP request")
		return
	}

	userPatch := userPatchFromRequest(request)

	userDomain, err := h.usersService.PatchUser(ctx, userID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch user")
		return
	}

	response := PatchUserResponse(userDTOFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusOK)

}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(
		request.FullName.ToDomain(),
		request.PhoneNumber.ToDomain(),
	)
}
