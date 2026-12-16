package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/kleinspeedy/christmas-bingo/internal/api"
	"github.com/kleinspeedy/christmas-bingo/internal/db"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
	"github.com/kleinspeedy/christmas-bingo/internal/service"
	"github.com/kleinspeedy/christmas-bingo/internal/web"
)

type healthBody struct {
	Status string `json:"status"`
}

type healthOutput struct {
	Body healthBody
}

func main() {
	// TODO: Implement parsing function for env variables and config
	database, err := db.Open(os.Getenv("DATABASE_PATH"))
	if err != nil {
		log.Fatalf("initialize database: %v", err)
	}

	defer database.Close()
	address := os.Getenv("ADDR")
	if address == "" {
		address = ":8080"
	}

	apiMux := http.NewServeMux()
	// TODO: Get version from git config
	apiServer := humago.New(apiMux, huma.DefaultConfig("Christmas Bingo API", "1.0.0"))
	sessions := service.NewSessionStore()
	authService := service.NewAuthService(repository.NewUserRepository(database), sessions)
	gameService := service.NewGameService(
		repository.NewGameRepository(database),
		repository.NewPromptRepository(database),
		sessions,
	)
	api.RegisterAuthRoutes(apiServer, authService)
	api.RegisterGameRoutes(apiServer, gameService)
	huma.Register(apiServer, huma.Operation{
		OperationID: "health",
		Method:      http.MethodGet,
		Path:        "/api/health",
		Summary:     "Check API health",
	}, func(context.Context, *struct{}) (*healthOutput, error) {
		return &healthOutput{Body: healthBody{Status: "ok"}}, nil
	})

	handler, err := web.Handler(apiMux)
	if err != nil {
		log.Fatalf("initialize frontend handler: %v", err)
	}

	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Christmas Bingo listening on %s", address)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server: %v", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shut down HTTP server: %v", err)
		}
	}
}
