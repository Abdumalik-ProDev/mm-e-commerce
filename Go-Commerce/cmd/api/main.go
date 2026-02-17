package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"

	_ "go-commerce/docs"
	apphttp "go-commerce/internal/interfaces/http"
	"go-commerce/internal/interfaces/http/handler"
	imiddleware "go-commerce/internal/interfaces/http/middleware"

	"go-commerce/internal/application/ports"
	"go-commerce/internal/application/service"
	"go-commerce/internal/infrastructure/cache"
	"go-commerce/internal/infrastructure/config"
	"go-commerce/internal/infrastructure/db"
	"go-commerce/internal/infrastructure/logger"
	"go-commerce/internal/infrastructure/pubsub"
	"go-commerce/internal/infrastructure/repository"
	"go-commerce/internal/infrastructure/security"
	"go-commerce/internal/infrastructure/workers"
)

// @title Go-Commerce API
// @version 1.0
// @description Production-ready modular monolith E-Commerce backend API.
// @BasePath /api/v1
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer access token. Example: "Bearer <token>"
func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New("info")
	ctx := context.Background()

	pgPool, err := db.NewPostgresPool(ctx, cfg.Postgres.DSN)
	if err != nil {
		return err
	}
	defer pgPool.Close()
	if err := db.RunMigrations(cfg.Postgres.DSN, cfg.MigrationsPath); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	log.Info("database migrations applied", "path", cfg.MigrationsPath)

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer redisClient.Close()

	txMgr := db.NewTxManager(pgPool)
	clock := ports.RealClock{}

	userRepo := repository.NewUserPostgres(pgPool)
	productRepo := repository.NewProductPostgres(pgPool)
	inventoryRepo := repository.NewInventoryPostgres(pgPool)
	cartRepo := repository.NewCartPostgres(pgPool)
	orderRepo := repository.NewOrderPostgres(pgPool)
	paymentRepo := repository.NewPaymentPostgres(pgPool)
	outboxRepo := repository.NewOutboxPostgres(pgPool)
	refreshRepo := repository.NewRefreshSessionRedis(redisClient)

	cacheAdapter := cache.New(redisClient)
	pubsubAdapter := pubsub.New(redisClient)
	passwordHasher := security.NewBcryptHasher()
	tokenMgr := security.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)

	authSvc := service.NewAuthService(userRepo, refreshRepo, passwordHasher, tokenMgr)
	userSvc := service.NewUserService(userRepo, passwordHasher)
	productSvc := service.NewProductService(productRepo, cacheAdapter)
	inventorySvc := service.NewInventoryService(inventoryRepo, productRepo)
	cartSvc := service.NewCartService(cartRepo, productRepo)
	orderSvc := service.NewOrderService(orderRepo, cartRepo, inventoryRepo, outboxRepo, txMgr, clock)
	paymentSvc := service.NewPaymentService(paymentRepo, orderRepo, inventoryRepo, outboxRepo, txMgr, clock)

	healthHandler := handler.NewHealthHandler()
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)
	productHandler := handler.NewProductHandler(productSvc)
	inventoryHandler := handler.NewInventoryHandler(inventorySvc)
	cartHandler := handler.NewCartHandler(cartSvc)
	orderHandler := handler.NewOrderHandler(orderSvc, cfg.Payment.Mode, paymentSvc)
	paymentHandler := handler.NewPaymentHandler(paymentSvc)

	router := apphttp.NewRouter(
		tokenMgr,
		apphttp.Handlers{
			Health:    healthHandler,
			Auth:      authHandler,
			User:      userHandler,
			Product:   productHandler,
			Inventory: inventoryHandler,
			Cart:      cartHandler,
			Order:     orderHandler,
			Payment:   paymentHandler,
		},
		imiddleware.Logging(log),
		imiddleware.Recovery(log),
	)

	srv := &http.Server{
		Addr:         cfg.HTTP.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	outboxWorker := workers.NewOutboxRelayWorker(log, outboxRepo, pubsubAdapter, cfg.Outbox.PollInterval, cfg.Outbox.BatchSize)
	go outboxWorker.Start(ctx)

	if cfg.Payment.Mode == "async" {
		msgCh, errCh := pubsubAdapter.Subscribe(ctx, workers.OrderEventsChannel)
		paymentWorker := workers.NewPaymentEventWorker(log, paymentSvc, "mock_auto")
		go paymentWorker.Start(ctx, msgCh, errCh)
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server starting", "addr", cfg.HTTP.Address)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
		return err
	}
	log.Info("server stopped")
	return nil
}
