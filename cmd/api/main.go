// Command api запускает REST API сервис управления задачами.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"taskmanager/internal/cache"
	"taskmanager/internal/circuitbreaker"
	"taskmanager/internal/config"
	"taskmanager/internal/db"
	"taskmanager/internal/emailmock"
	"taskmanager/internal/handler"
	"taskmanager/internal/repository"
	"taskmanager/internal/service"
)

func main() {
	configPath := flag.String("config", "", "путь к config.yaml (по умолчанию ./config.yaml)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("не удалось загрузить конфигурацию: %v", err)
	}

	mysqlDB, err := db.NewMySQL(cfg.Database)
	if err != nil {
		log.Fatalf("не удалось подключиться к MySQL: %v", err)
	}
	defer mysqlDB.Close()

	if err := db.RunMigrations(mysqlDB); err != nil {
		log.Fatalf("не удалось применить миграции: %v", err)
	}
	log.Println("миграции успешно применены")

	redisClient, err := db.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatalf("не удалось подключиться к Redis: %v", err)
	}
	defer redisClient.Close()

	userRepo := repository.NewUserRepository(mysqlDB)
	teamRepo := repository.NewTeamRepository(mysqlDB)
	taskRepo := repository.NewTaskRepository(mysqlDB)
	commentRepo := repository.NewCommentRepository(mysqlDB)
	analyticsRepo := repository.NewAnalyticsRepository(mysqlDB)

	taskCache := cache.NewTaskCache(redisClient, cfg.Cache.TaskListTTL())

	emailClient := emailmock.NewClient()
	emailBreaker := circuitbreaker.NewEmailBreaker(
		emailClient,
		uint32(cfg.Email.CircuitBreakerMaxFailures),
		cfg.Email.CircuitBreakerTimeout(),
	)

	tokenManager := service.NewTokenManager(cfg.JWT.Secret, cfg.JWT.TTL())

	authService := service.NewAuthService(userRepo, tokenManager)
	teamService := service.NewTeamService(teamRepo, userRepo, emailBreaker)
	taskService := service.NewTaskService(taskRepo, teamRepo, taskCache)
	commentService := service.NewCommentService(commentRepo, taskRepo, teamRepo)
	analyticsService := service.NewAnalyticsService(analyticsRepo)

	handlers := handler.Handlers{
		Auth:      handler.NewAuthHandler(authService),
		Teams:     handler.NewTeamHandler(teamService),
		Tasks:     handler.NewTaskHandler(taskService),
		Comments:  handler.NewCommentHandler(commentService),
		Analytics: handler.NewAnalyticsHandler(analyticsService),
	}

	router := handler.NewRouter(handlers, tokenManager, redisClient, cfg.RateLimit.RequestsPerMinute)

	srv := &http.Server{
		Addr:         ":" + strconv.Itoa(cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout(),
		WriteTimeout: cfg.Server.WriteTimeout(),
	}

	go func() {
		log.Printf("сервер запущен на порту %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("сервер завершился с ошибкой: %v", err)
		}
	}()

	waitForShutdown(srv, cfg.Server.ShutdownTimeout())
}

func waitForShutdown(srv *http.Server, timeout time.Duration) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("получен сигнал завершения, начинаем graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("ошибка при graceful shutdown: %v", err)
	} else {
		log.Println("сервер корректно остановлен")
	}
}
