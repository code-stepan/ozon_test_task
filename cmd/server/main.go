package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"ozon-posts-api/internal/config"
	gqlhandler "ozon-posts-api/internal/handler/graphql"
	"ozon-posts-api/internal/repository"
	"ozon-posts-api/internal/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	var postRepo repository.PostRepository
	var commentRepo repository.CommentRepository

	if cfg.StorageType == "postgres" {
		dsn := fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
		)

		db, err := sql.Open("postgres", dsn)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		defer db.Close()

		if err := db.Ping(); err != nil {
			log.Fatalf("Failed to ping database: %v", err)
		}

		if err := repository.RunMigrations(context.Background(), db); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}

		postRepo = repository.NewPostPostgresRepo(db)
		commentRepo = repository.NewCommentPostgresRepo(db)
		log.Println("Using PostgreSQL storage")
	} else {
		postRepo = repository.NewPostMemoryRepo()
		commentRepo = repository.NewCommentMemoryRepo()
		log.Println("Using in-memory storage")
	}

	postService := service.NewPostService(postRepo)
	commentService := service.NewCommentService(commentRepo, postRepo)

	gqlResolver, err := gqlhandler.NewResolver(postService, commentService)
	if err != nil {
		log.Fatalf("Failed to initialize GraphQL resolver: %v", err)
	}

	http.Handle("/", gqlResolver.Handler())
	http.Handle("/ws", gqlResolver.SubscriptionHandler())

	log.Printf("Server starting on http://localhost:%s", cfg.HTTPPort)
	log.Printf("GraphQL endpoint: http://localhost:%s/query", cfg.HTTPPort)
	log.Printf("WebSocket endpoint: ws://localhost:%s/ws", cfg.HTTPPort)

	server := &http.Server{
		Addr: ":" + cfg.HTTPPort,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
