package core_http_server

import (
	"net/http"
	"strings"

	core_http_middleware "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/middleware"
)

type ApiVersion string

var (
	ApiVersion1 = ApiVersion("v1")
	ApiVersion2 = ApiVersion("v2")
	ApiVersion3 = ApiVersion("v3")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion ApiVersion
	middleware []core_http_middleware.Middleware
}

func NewAPIVersionRouter(
	apiVersion ApiVersion,
	middleware ...core_http_middleware.Middleware,
) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersion,
		middleware: middleware,
	}
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	// group routes by normalized path (handle path parameters like /items/{id} -> /items/)
	byPath := make(map[string]map[string]http.Handler)

	for _, route := range routes {
		path := route.Path
		if len(path) == 0 || path[0] != '/' {
			path = "/" + path
		}

		// if contains parameter like {id}, use prefix until '{' and ensure trailing slash
		if idx := strings.Index(path, "{"); idx != -1 {
			path = path[:idx]
			if !strings.HasSuffix(path, "/") {
				path += "/"
			}
		}

		if _, ok := byPath[path]; !ok {
			byPath[path] = make(map[string]http.Handler)
		}

		// apply route-specific middleware around handler
		h := route.WithMidleware()
		byPath[path][route.Method] = h
	}

	// register one handler per normalized path that dispatches by method
	for path, methods := range byPath {
		r.Handle(path, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if h, ok := methods[req.Method]; ok {
				h.ServeHTTP(w, req)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
		}))
	}
}

func (r *APIVersionRouter) WithMiddleware() http.Handler {
	return core_http_middleware.ChainMiddleware(
		r,
		r.middleware...,
	)
}
