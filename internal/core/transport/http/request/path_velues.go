package core_http_request

import (
	"fmt"
	"net/http"
	"path"
	"strconv"

	core_errors "github.com/JohnsonRock3000/golang-TODO_app/internal/core/errors"
)

func GetIntPathValue(r *http.Request, key string) (int, error) {
	// Extract last path segment as a fallback for path parameters, e.g. /tasks/123 -> "123"
	seg := path.Base(r.URL.Path)
	if seg == "" || seg == "/" || seg == "tasks" || seg == "users" {
		return 0, fmt.Errorf("no key=%s in path value: %w", key, core_errors.ErrInvalidArgument)
	}

	val, err := strconv.Atoi(seg)
	if err != nil {
		return 0, fmt.Errorf("path value=%s by key=%s no a valid integer: %v: %w", seg, key, err, core_errors.ErrInvalidArgument)
	}

	return val, nil
}
