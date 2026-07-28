package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/JohnsonRock3000/golang-TODO_app/internal/core/config"
	core_logger "github.com/JohnsonRock3000/golang-TODO_app/internal/core/logger"
	core_pgx_pool "github.com/JohnsonRock3000/golang-TODO_app/internal/core/repository/postgres/pool/pgx"
	core_http_middleware "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/middleware"
	core_http_server "github.com/JohnsonRock3000/golang-TODO_app/internal/core/transport/http/server"
	statistics_postgres_repository "github.com/JohnsonRock3000/golang-TODO_app/internal/features/statistics/repository/postgres"
	statistics_service "github.com/JohnsonRock3000/golang-TODO_app/internal/features/statistics/service"
	statistics_transport_http "github.com/JohnsonRock3000/golang-TODO_app/internal/features/statistics/transport/http"
	tasks_postgres_repository "github.com/JohnsonRock3000/golang-TODO_app/internal/features/tasks/repository/postgres"
	tasks_service "github.com/JohnsonRock3000/golang-TODO_app/internal/features/tasks/service"
	tasks_transport_http "github.com/JohnsonRock3000/golang-TODO_app/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/JohnsonRock3000/golang-TODO_app/internal/features/users/repository/postgres"
	user_service "github.com/JohnsonRock3000/golang-TODO_app/internal/features/users/service"
	users_transport_http "github.com/JohnsonRock3000/golang-TODO_app/internal/features/users/transport/http"
	web_fs_repository "github.com/JohnsonRock3000/golang-TODO_app/internal/features/web/repository/file_system"
	web_service "github.com/JohnsonRock3000/golang-TODO_app/internal/features/web/service"
	web_transport_http "github.com/JohnsonRock3000/golang-TODO_app/internal/features/web/transport/http"
	"go.uber.org/zap"

	_ "github.com/JohnsonRock3000/golang-TODO_app/docs"
)

// @title       Golang Todo API
// @wersion     1.0
// @description Todo Application REST-API schema
// @host        localhost:5050
// @BasePath    /api/v1
func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init aplication logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("application time zone", zap.Any("zone", time.Local))

	logger.Debug("Initializing postgres connection pool")

	pool, err := core_pgx_pool.NewPool(
		ctx, core_pgx_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("Initializing feature", zap.String("feature", "users"))
	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := user_service.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("Initializing feature", zap.String("feature", "tasks"))
	tasksRepository := tasks_postgres_repository.NewTaskRepository(pool)
	tasksService := tasks_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(tasksService)

	logger.Debug("Initializing feature", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHendler(statisticsService)

	logger.Debug("Initializing feature", zap.String("feature", "web"))
	webRepository := web_fs_repository.NewWebRepository()
	webService := web_service.NewWebService(webRepository)
	webTransport := web_transport_http.NewWebHTTPhandler(webService)

	logger.Debug("Initializing HTTP server")
	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)

	apiVersionRouterv1 := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouterv1.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouterv1.RegisterRoutes(tasksTransportHTTP.Routes()...)
	apiVersionRouterv1.RegisterRoutes(statisticsTransportHTTP.Routes()...)
	httpServer.RegisterAPIRouters(apiVersionRouterv1)
	httpServer.RegisterDefaultRoutes()
	httpServer.RegisterSwagger()
	httpServer.RegisterRoutes(webTransport.Routes()...)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
