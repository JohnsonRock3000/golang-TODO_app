package core_http_server

import (
	"net/http"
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
}

func NewAPIVersionRouter(apiVersion ApiVersion) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersion,
	}
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	// build map[path]map[method]handler
	byPath := make(map[string]map[string]http.HandlerFunc)

	for _, route := range routes {
		path := route.Path
		if len(path) == 0 || path[0] != '/' {
			path = "/" + path
		}

		if _, ok := byPath[path]; !ok {
			byPath[path] = make(map[string]http.HandlerFunc)
		}
		byPath[path][route.Method] = route.Handler
	}

	// register one handler per path that dispatches by method
	for path, methods := range byPath {
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if h, ok := methods[req.Method]; ok {
				h(w, req)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
		})

		r.ServeMux.Handle(path, handler)
	}
}
