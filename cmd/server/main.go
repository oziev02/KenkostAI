package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oziev02/kenkostai/internal/config"
	httpHandler "github.com/oziev02/kenkostai/internal/delivery/http"
	"github.com/oziev02/kenkostai/internal/infrastructure/gpt"
	"github.com/oziev02/kenkostai/internal/infrastructure/logger"
	postgresRepo "github.com/oziev02/kenkostai/internal/infrastructure/repository/postgres"
	"github.com/oziev02/kenkostai/internal/usecase"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Инициализируем логгер
	log, err := logger.NewZapLogger(cfg.Logger.Level)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting KenkostAI server")

	// Подключаемся к БД
	db, err := pgxpool.New(context.Background(), cfg.Database.DSN())
	if err != nil {
		log.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()

	log.Info("Connected to database")

	// Инициализируем репозитории
	productRepo := postgresRepo.NewProductRepository(db)
	pharmacyRepo := postgresRepo.NewPharmacyRepository(db)
	cartRepo := postgresRepo.NewCartRepository(db)
	embeddingRepo := postgresRepo.NewEmbeddingRepository(db, cfg.OpenAI.APIKey, cfg.OpenAI.BaseURL)

	// Инициализируем GPT клиент
	gptClient := gpt.NewOpenAIClient(cfg.OpenAI.APIKey, cfg.OpenAI.BaseURL, cfg.OpenAI.Model)

	// Инициализируем генератор технических кодов
	codeGen := usecase.NewTechnicalCodeGenerator()

	// Инициализируем use case
	messageHandler := usecase.NewMessageHandler(
		gptClient,
		productRepo,
		pharmacyRepo,
		cartRepo,
		embeddingRepo,
		log,
		codeGen,
	)

	// Инициализируем HTTP handler
	handler := httpHandler.NewHandler(messageHandler, log)

	// Создаем роутер
	router := httpHandler.Router(handler)

	// Создаем HTTP сервер
	srv := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем сервер в горутине
	go func() {
		log.Info("Server starting", "address", cfg.Server.Address())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed", "error", err)
		}
	}()

	// Ожидаем сигнал для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Server exited")
}

