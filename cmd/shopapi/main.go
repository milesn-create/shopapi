package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/milesn-create/shopapi/internal/config"
	"github.com/milesn-create/shopapi/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := repository.NewPool(context.Background(), cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)
	r.Route("/api/v1/", func(r chi.Router) {

	})
	log.Fatal(http.ListenAndServe(":"+cfg.AppPort, r))
}
