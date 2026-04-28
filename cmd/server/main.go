package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/nischitha/items-api/internal/handler"
	"github.com/nischitha/items-api/internal/middleware"
	"github.com/nischitha/items-api/internal/repository"
	"github.com/nischitha/items-api/internal/service"
	"github.com/nischitha/items-api/pkg/cache"
	"github.com/nischitha/items-api/pkg/database"
)

// @title           Items API
// @version         1.0
// @description     A production-grade REST API for inventory management built with Go, Gin, PostgreSQL and Redis.
// @contact.name    Nischitha Raveendra Kumar
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	// Load .env file if present (ignored in production)
	_ = godotenv.Load()

	// ── Database ──────────────────────────────────────────────────────────────
	db, err := database.Connect(database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		Name:     getEnv("DB_NAME", "itemsdb"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// ── Cache ─────────────────────────────────────────────────────────────────
	redisClient, err := cache.Connect(cache.Config{
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	// ── Wire layers ───────────────────────────────────────────────────────────
	repo := repository.NewPostgresRepository(db)
	svc := service.NewItemService(repo, redisClient)
	itemHandler := handler.NewItemHandler(svc)

	// ── Router ────────────────────────────────────────────────────────────────
	if getEnv("APP_ENV", "development") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// Health check — useful for Kubernetes liveness/readiness probes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	itemHandler.RegisterRoutes(v1)

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + getEnv("PORT", "8080"),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("[server] listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[server] shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("[server] stopped")
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
