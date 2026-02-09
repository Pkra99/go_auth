package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pkra99/go_auth/internal/application/useCase"
	"github.com/Pkra99/go_auth/internal/delivery/http"
	"github.com/Pkra99/go_auth/internal/delivery/http/handler"
	"github.com/Pkra99/go_auth/internal/infrastructure/config"
	"github.com/Pkra99/go_auth/internal/infrastructure/persistence/postgres"
)

func main() {

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Println("Configuration loaded")

	// Connect to database
	db, err := postgres.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to establish Database connection: %v", err)
	}
	defer db.Close()

	log.Println("Connected to postgres Database")

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	tokenRepo := postgres.NewTokenRepository(db)
	sessionRepo := postgres.NewSessionRepository(db)

	// Initialize use cases
	registerUC := useCase.NewRegisterUseCase(userRepo, tokenRepo, sessionRepo)
	loginUC := useCase.NewLoginUseCase(userRepo, tokenRepo, sessionRepo)
	refreshTokenUC := useCase.NewRefreshTokenUseCase(userRepo, tokenRepo)
	verifyTokenUC := useCase.NewVerifyTokenUseCase(tokenRepo)
	logoutUC := useCase.NewLogoutUseCase(tokenRepo, sessionRepo)

	userProfileUC := useCase.NewUserProfileUseCase(userRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(registerUC, loginUC, refreshTokenUC, verifyTokenUC, logoutUC)
	userHandler := handler.NewUserHandler(userProfileUC)

	// Initialize router
	router := http.NewRouter(authHandler, userHandler)
	routeHandler := router.SetupRoutes()

	// Initialize server
	server := http.NewServer(routeHandler, &cfg.Server)

	// Graceful shutdown setup
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on %s", server.Address())
		if err := server.Start(); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("Shutting down the server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Failed to shutdown server: %v", err)
	}
	log.Println("Server stopped")
}

// FULL FLOW DIAGRAM
//  main()
//    │
//    ├─► Load Config
//    ├─► Connect Database
//    ├─► Create Repositories
//    ├─► Create Use Cases
//    ├─► Create Handlers
//    ├─► Create Router
//    └─► Start Server
