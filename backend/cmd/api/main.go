package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/config"
	httpdelivery "github.com/framest/go-gcp-cloudnative-api/backend/internal/delivery/http"
	authinfra "github.com/framest/go-gcp-cloudnative-api/backend/internal/infrastructure/auth"
	pubsubinfra "github.com/framest/go-gcp-cloudnative-api/backend/internal/infrastructure/pubsub"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/repository"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
	applogger "github.com/framest/go-gcp-cloudnative-api/backend/pkg/logger"
)

func main() {
	log := applogger.New()
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := repository.RunMigrations(cfg.DatabaseURL); err != nil {
		return err
	}

	db, err := repository.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	userRepo := repository.NewPostgresUserRepository(db)
	taskRepo := repository.NewPostgresTaskRepository(db)
	jwtSvc := authinfra.NewJWTService(cfg.JWTSecret, cfg.JWTExpiry)

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pub, err := pubsubinfra.NewPublisher(rootCtx, cfg.GCPProjectID, cfg.PubSubTopicID, cfg.DisablePubSub, log)
	if err != nil {
		return err
	}
	defer pub.Close()

	sub, err := pubsubinfra.NewSubscriber(rootCtx, cfg.GCPProjectID, cfg.PubSubSubID, cfg.DisablePubSub, log)
	if err != nil {
		return err
	}
	defer sub.Close()

	var wg sync.WaitGroup
	sub.Run(rootCtx, &wg)

	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, log)

	router := httpdelivery.NewRouter(authUC, taskUC, jwtSvc, cfg.CORSAllowOrigins)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-rootCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}

	wg.Wait()
	return nil
}
