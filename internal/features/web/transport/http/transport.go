package web_transport_http

import (
	core_http_server "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/server"
)

type WebHTTPHandler struct {
	webService WebService
}

type WebService interface {
	GetMainPage() ([]byte, error)
}

func NewWebHTTPhandler(
	webservice WebService,
) *WebHTTPHandler {
	return &WebHTTPHandler{
		webService: webservice,
	}
}

func (h *WebHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{}
}
