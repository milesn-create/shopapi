package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/milesn-create/shopapi/internal/config"
	"github.com/milesn-create/shopapi/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := repository.NewPool(context.Background(), cfg.DSN())
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)
	r.Route("/api/v1/", func(r chi.Router) {
	})
	return fmt.Errorf("listen and serve: %w", http.ListenAndServe(":"+cfg.AppPort, r))
}
