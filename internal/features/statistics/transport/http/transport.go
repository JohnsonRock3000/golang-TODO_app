package statistics_transport_http

import (
	"context"
	"net/http"
	"time"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
	core_http_server "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/server"
)

type StatisticsHTTPHendler struct {
	statisticsService StatisticsService
}

type StatisticsService interface {
	GetStatistics(ctx context.Context, userID *int, from *time.Time, to *time.Time) (domain.Statistics, error)
}

func NewStatisticsHTTPHendler(
	statisticsService StatisticsService,
) *StatisticsHTTPHendler {
	return &StatisticsHTTPHendler{
		statisticsService: statisticsService,
	}
}

func (h *StatisticsHTTPHendler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/statistics",
			Handler: h.GetStatistics,
		},
	}
}
