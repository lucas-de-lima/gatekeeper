package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/config"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/service"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/handler"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/middleware"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.AppEnv, cfg.LogLevel, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to create database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPing()
	if err := pool.Ping(pingCtx); err != nil {
		log.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	tokenGen, err := service.NewJWTTokenGenerator(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		log.Error("failed to initialize jwt token generator", "error", err)
		os.Exit(1)
	}

	hasher, err := service.NewBcryptHasher()
	if err != nil {
		log.Error("failed to initialize bcrypt hasher", "error", err)
		os.Exit(1)
	}
	queries := db.New(pool)
	userRepo := repository.NewUserRepository(queries).WithPool(pool)
	authUC := usecase.NewAuthenticateUser(userRepo, hasher, tokenGen, cfg.JWTTTL, hasher.DummyHash())
	authHandler := handler.NewAuthHandler(authUC, log)
	createUserUC := usecase.NewCreateUser(userRepo, hasher)
	userHandler := handler.NewUserHandler(createUserUC, userRepo, log)

	unitRepo := repository.NewUnitRepository(queries)
	createUnitUC := usecase.NewCreateUnit(unitRepo)
	listUnitsUC := usecase.NewListUnits(unitRepo)
	unitHandler := handler.NewUnitHandler(createUnitUC, listUnitsUC, log)

	residentRepo := repository.NewResidentRepository(queries)
	createResidentUC := usecase.NewCreateResident(residentRepo, unitRepo)
	listResidentsUC := usecase.NewListResidents(residentRepo)
	residentHandler := handler.NewResidentHandler(createResidentUC, listResidentsUC, log)

	orderRepo := repository.NewOrderRepository(queries)
	notifier := service.NewLogNotifier(log)
	registerOrderUC := usecase.NewRegisterOrder(orderRepo, notifier)
	listOrdersUC := usecase.NewListOrders(orderRepo)
	deliverOrderUC := usecase.NewDeliverOrder(orderRepo)
	orderHandler := handler.NewOrderHandler(registerOrderUC, listOrdersUC, deliverOrderUC, log)

	router := chi.NewRouter()
	router.Use(chimw.RequestID)
	router.Use(chimw.Recoverer)
	router.Use(middleware.RequestLogger(log))
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		if err := pool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unavailable"}` + "\n"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
	})
	router.Post("/api/v1/login", authHandler.Login)

	router.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(tokenGen))

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole("ADMIN"))
			r.Post("/api/v1/users", userHandler.Create)
			r.Get("/api/v1/users", userHandler.List)
			r.Post("/api/v1/units", unitHandler.Create)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole("ADMIN", "GATEKEEPER"))
			r.Get("/api/v1/units", unitHandler.List)
			r.Post("/api/v1/residents", residentHandler.Create)
			r.Get("/api/v1/residents", residentHandler.List)
			r.Post("/api/v1/orders", orderHandler.Create)
			r.Get("/api/v1/orders", orderHandler.List)
			r.Post("/api/v1/orders/{id}/deliver", orderHandler.Deliver)
		})
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("gatekeeper starting", "env", cfg.AppEnv, "port", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("gatekeeper shutting down")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}
