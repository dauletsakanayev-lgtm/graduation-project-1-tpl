package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/accrual"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/handlers"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/middleware"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/service"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/storage"
	"github.com/go-chi/chi"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := parseConfig()

	// подключение к БД
	db, err := storage.NewPostgresDB(cfg.DatabaseIRI)
	if err != nil {
		log.Fatal().Err(err).Msg("connect to db")
	}
	defer db.Close()

	repo := storage.NewPostgresRepository(db)
	svc := service.New(repo, cfg.JWTSecret)
	h := handlers.New(svc)

	//контекст для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	//запуск accrual worker
	accrualClient := accrual.NewClient(cfg.AccrualSystemAddr)
	worker := accrual.NewWorker(accrualClient, repo)
	go worker.Run(ctx)

	//роутер
	r := chi.NewRouter()
	r.Use(middleware.RequestLogger)
	r.Use(middleware.GzipMiddleware)

	//публичные эндпоинты
	r.Post("/api/user/register", h.Register)
	r.Post("/api/user/login", h.Login)

	//защищённые JWT
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Post("/api/user/orders", h.SubmitOrder)
		r.Get("/api/user/orders", h.GetOrders)
		r.Get("/api/user/balance", h.GetBalance)
		r.Post("/api/user/balance/withdraw", h.Withdraw)
		r.Get("/api/user/withdrawals", h.GetWithdrawals)
	})

	srv := &http.Server{
		Addr:         cfg.RunAddress,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("addr", cfg.RunAddress).Msg("server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Info().Msg("shutting down")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("shutdown error")
	}
}
