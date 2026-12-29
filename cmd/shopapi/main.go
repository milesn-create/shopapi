package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/milesn-create/shopapi/internal/config"
	"github.com/milesn-create/shopapi/internal/handler"
	"github.com/milesn-create/shopapi/internal/repository"
	"github.com/milesn-create/shopapi/internal/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("app stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := repository.NewPool(ctx, cfg.DSN())
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	repositoryAddress := repository.NewAddressRepository(pool)

	repositorySupplier := repository.NewSupplierRepository(pool)
	serviceSupplier := service.NewSupplierService(repositoryAddress, repositorySupplier)
	handlerSupplier := handler.NewSupplierHandler(serviceSupplier)

	repositoryClient := repository.NewClientRepository(pool)
	serviceClient := service.NewClientService(repositoryAddress, repositoryClient)
	handlerClient := handler.NewClientHandler(serviceClient)

	repositoryProduct := repository.NewProductRepository(pool)
	serviceProduct := service.NewProductService(repositoryProduct)
	handlerProduct := handler.NewProductHandler(serviceProduct)

	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)
	r.Route("/api/v1/", func(r chi.Router) {
		r.Get("/suppliers", handlerSupplier.GetAll)
		r.Get("/suppliers/{id}", handlerSupplier.GetByID)
		r.Post("/suppliers", handlerSupplier.Create)
		r.Delete("/suppliers/{id}", handlerSupplier.DeleteByID)
		r.Patch("/suppliers/{id}/address", handlerSupplier.UpdateAddress)

		r.Post("/clients", handlerClient.Create)
		r.Delete("/clients/{id}", handlerClient.DeleteByID)
		r.Patch("/clients/{id}/address", handlerClient.UpdateAddress)
		r.Get("/clients", handlerClient.GetAll)
		r.Get("/clients/search", handlerClient.GetByNameAndSurname)

		r.Post("/products", handlerProduct.Create)
		r.Get("/products/{id}", handlerProduct.GetByID)
		r.Delete("/products/{id}", handlerProduct.DeleteByID)
		r.Patch("/products/{id}/stock", handlerProduct.DecreaseStock)
		r.Get("/products", handlerProduct.GetAvailable)

	})
	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	slog.Info("starting server", "addr", srv.Addr)
	go func() {
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		slog.Info("shutting down server", "addr", srv.Addr)
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = srv.Shutdown(shutdownCtx)
		if err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		return nil
	}
}
