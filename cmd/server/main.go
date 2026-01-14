package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ktrkumarbablu/keycloakauthservice/internal/config"
	"ktrkumarbablu/keycloakauthservice/internal/handler"
	"ktrkumarbablu/keycloakauthservice/internal/repository"
	"ktrkumarbablu/keycloakauthservice/internal/service"
	"ktrkumarbablu/keycloakauthservice/pkg/db"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Connect to Database (GORM) - For local data persistence if needed
	// Note: Keycloak has its own Postgres. This intance is for this service's local data.
	// If we share the same DB instance, we should use a different database name.
	// For now, we connect to the same Postgres instance but maybe we should ensure the DB exists.
	// The docker-compose creates 'keycloak' DB. We might need 'auth_service' DB if we really store data.
	// But given the prompt, we just need to ensure connection works.
	_, err := db.Connect(cfg.PostgresDSN)
	if err != nil {
		log.Printf("Warning: Could not connect to local database: %v. Continuing as Keycloak is primary.", err)
	} else {
		log.Println("Connected to Postgres via GORM")
	}

	// 3. Setup Layers
	authRepo := repository.NewAuthRepository(cfg)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	tokenService := service.NewTokenService(cfg)
	tokenHandler := handler.NewTokenHandler(tokenService)

	// 4. Setup Router
	r := gin.Default()

	// Health Check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP"})
	})

	// Auth Routes
	auth := r.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/verify", authHandler.VerifyToken)
		auth.POST("/logout", authHandler.Logout)
	}

	// Admin/Management Routes
	admin := r.Group("/admin")
	{
		admin.POST("/users", authHandler.CreateUser)
		admin.GET("/users/:id", authHandler.GetUser)
		admin.POST("/roles", authHandler.CreateRole)
		admin.GET("/roles/:name", authHandler.GetRole)
	}

	// Generic JWT Routes
	jwtRoutes := r.Group("/jwt")
	{
		jwtRoutes.POST("/create", tokenHandler.GenerateToken)
		jwtRoutes.POST("/verify", tokenHandler.VerifyToken)
	}

	// 5. Setup Server with Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so don't need to add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
