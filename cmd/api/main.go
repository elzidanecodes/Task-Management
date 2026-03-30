package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elzidanecodes/Task-Management/internal/config"
	"github.com/elzidanecodes/Task-Management/internal/event"
	eventhandler "github.com/elzidanecodes/Task-Management/internal/event/handler"
	"github.com/elzidanecodes/Task-Management/internal/handler"
	"github.com/elzidanecodes/Task-Management/internal/middleware"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/elzidanecodes/Task-Management/internal/service"
)

func main() {
	// SETUP DATABASE
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("Gagal koneksi database: %v", err)
	}
	defer db.Close()

	// SETUP REPOSITORY
	userRepo := repository.NewUserRepositoryPostgres(db)

	// SETUP SERVICE
	userService := service.NewUserService(userRepo)

	// SETUP HANDLER
	userHandler := handler.NewUserHandler(userService)

	// SETUP PROJECT
	projectRepo := repository.NewProjectRepositoryPostgres(db)
	projectService := service.NewProjectService(projectRepo)
	projectHandler := handler.NewProjectHandler(projectService)

	// SETUP EVENT BUS + WORKER
	eventBus := event.NewMemoryBus()
	eventWorker := event.NewWorker(eventBus, event.WithWorkerCount(3))

	// REGISTER EVENT HANDLERS
	// Log handlers — audit trail untuk semua event
	eventWorker.Subscribe(event.TaskCreated, eventhandler.OnTaskCreatedLog)
	eventWorker.Subscribe(event.TaskUpdated, eventhandler.OnTaskUpdatedLog)
	eventWorker.Subscribe(event.TaskDeleted, eventhandler.OnTaskDeletedLog)
	eventWorker.Subscribe(event.TaskAssigned, eventhandler.OnTaskAssignedLog)

	// Notification handlers — simulate push/email notifications
	eventWorker.Subscribe(event.TaskCreated, eventhandler.OnTaskCreatedNotify)
	eventWorker.Subscribe(event.TaskUpdated, eventhandler.OnTaskUpdatedNotify)
	eventWorker.Subscribe(event.TaskAssigned, eventhandler.OnTaskAssignedNotify)

	// Start worker pool
	eventWorker.Start(context.Background())

	// SETUP TASK
	taskRepo := repository.NewTaskRepositoryPostgres(db)
	taskService := service.NewTaskService(taskRepo, eventBus)
	taskHandler := handler.NewTaskHandler(taskService)

	// SETUP ROUTER
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/register", userHandler.Register)
	mux.HandleFunc("/api/v1/login", userHandler.Login)
	mux.Handle("/api/v1/profile",
		middleware.JWTAuthMiddleware(http.HandlerFunc(userHandler.Profile)),
	)
	mux.Handle("/api/v1/projects",
		middleware.JWTAuthMiddleware(http.HandlerFunc(projectHandler.Projects)),
	)
	mux.Handle("/api/v1/projects/{projectID}/tasks",
		middleware.JWTAuthMiddleware(http.HandlerFunc(taskHandler.Tasks)),
	)
	mux.Handle("/api/v1/projects/{projectID}",
		middleware.JWTAuthMiddleware(http.HandlerFunc(projectHandler.ProjectByID)),
	)
	mux.Handle("/api/v1/projects/{projectID}/tasks/{taskID}",
		middleware.JWTAuthMiddleware(http.HandlerFunc(taskHandler.TaskByID)),
	)

	handlerChain := middleware.Recovery(
		middleware.RequestLogger(mux),
	)

	// PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// START SERVER
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handlerChain,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// GRACEFUL SHUTDOWN
	go func() {
		fmt.Printf("Server berjalan di http://localhost:%s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server gagal menyala: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	// Shutdown sequence: close bus (stop accepting) → wait worker (drain queue)
	if err := eventBus.Close(); err != nil {
		log.Printf("Event bus close error: %v", err)
	}
	eventWorker.Stop()

	log.Println("Server stopped gracefully")
}

