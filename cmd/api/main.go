package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/elzidanecodes/Task-Management/internal/config"
	"github.com/elzidanecodes/Task-Management/internal/handler"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/elzidanecodes/Task-Management/internal/service"
	"github.com/elzidanecodes/Task-Management/internal/middleware"
)

func main() {
	// 1. SETUP DATABASE
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("Gagal koneksi database: %v", err)
	}
	defer db.Close()

	// 2. SETUP REPOSITORY
	userRepo := repository.NewUserRepositoryPostgres(db)

	// 3. SETUP SERVICE
	userService := service.NewUserService(userRepo)

	// 4. SETUP HANDLER
	userHandler := handler.NewUserHandler(userService)

	// 5. SETUP ROUTER
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/register", userHandler.Register)
	mux.HandleFunc("/api/v1/login", userHandler.Login)
	mux.Handle("/api/v1/profile",
		middleware.JWTAuthMiddleware(http.HandlerFunc(userHandler.Profile)),
	)

	// 6. PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server berjalan di http://localhost:%s\n", port)

	// 7. START SERVER
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server gagal menyala: %v", err)
	}
}