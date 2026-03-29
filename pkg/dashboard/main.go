package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/contrib/fiberzerolog"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/franszhafran/lkc-back-end/lib/database"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/telemetry"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/repository"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/config"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/middlewares"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/routers"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/worker"
)

func main() {
	logger := log.InitLogger()

	if err := config.InitializeAppConfig(); err != nil {
		log.Error(err, fmt.Sprintf("%v", err))
		panic(err)
	}

	// Initialize OpenTelemetry
	tel, err := telemetry.Initialize(telemetry.Config{
		Enabled:       config.AppConfig.OtelEnabled,
		ServiceName:   config.AppConfig.OtelServiceName,
		ServiceVer:    config.AppConfig.OtelServiceVersion,
		OtlpEndpoint:  config.AppConfig.OtelExporterOtlpEndpoint,
		OtlpProtocol:  config.AppConfig.OtelExporterOtlpProtocol,
		TracesSampler: config.AppConfig.OtelTracesSampler,
	})
	if err != nil {
		log.Error(err, fmt.Sprintf("Failed to initialize OpenTelemetry: %v", err))
		panic(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tel.Shutdown(ctx); err != nil {
			log.Error(err, "Failed to shutdown OpenTelemetry")
		}
	}()

	// Initialize PostgreSQL
	db, err := database.InitializePostgres(config.GetPostgresConfig())
	if err != nil {
		log.Error(err, fmt.Sprintf("%v", err))
		panic(err)
	}
	defer db.Close()

	// Register OpenTelemetry plugin for GORM
	gormPlugin := telemetry.NewGormPlugin(tel)
	if err := db.GetDB().Use(gormPlugin); err != nil {
		log.Error(err, fmt.Sprintf("Failed to register GORM OpenTelemetry plugin: %v", err))
		panic(err)
	}

	// Run migrations
	if err := database.AutoMigrate(db.GetDB()); err != nil {
		log.Error(err, fmt.Sprintf("Failed to run migrations: %v", err))
		panic(err)
	}

	// Seed initial data
	if err := database.SeedInitialData(db.GetDB()); err != nil {
		log.Error(err, fmt.Sprintf("Failed to seed initial data: %v", err))
		panic(err)
	}

	cache, err := database.InitializeCache(config.AppConfig.CacheConfig)
	if err != nil {
		log.Error(err, fmt.Sprintf("%v", err))
		panic(err)
	}
	defer cache.Close()

	app := fiber.New(fiber.Config{
		ErrorHandler:          middlewares.ErrorHandler,
		JSONEncoder:           json.Marshal,
		JSONDecoder:           json.Unmarshal,
		DisableStartupMessage: !config.AppConfig.Debug,
		BodyLimit:             int(config.AppConfig.MaxUploadSize * 1024 * 1024),
	})

	app.Use(fiberzerolog.New(fiberzerolog.Config{
		Logger: &logger,
	}))

	// Add OpenTelemetry tracing middleware
	app.Use(middlewares.OtelMiddleware(tel))

	app.Use(recover.New()).Use(cors.New(cors.Config{
		AllowOrigins: config.AppConfig.WhitelistedOrigin,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Add rate limiting (100 requests per minute)
	app.Use(middlewares.RateLimitMiddleware(cache, 1000, 1*60*1000000000))

	routers.InitializeRouter(app, db, cache)

	// Start LLM Worker for processing async chat tasks
	llmTaskRepo := repository.NewLLMTaskRepository(db.GetDB())
	llmWorker := worker.NewLLMWorker(
		llmTaskRepo,
		config.AppConfig.AIServiceURL,
		config.AppConfig.AIServiceKey,
		time.Duration(config.AppConfig.LLMAIPollInterval)*time.Second, // how often to poll AI service for task status
		time.Duration(config.AppConfig.LLMAIPollTimeout)*time.Second,  // max time to wait for AI service task completion
		5*time.Second, // how often to poll our DB for pending tasks
		10,            // process up to 10 tasks per batch
	)

	// Start worker in background
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	go llmWorker.Start(workerCtx)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("Received shutdown signal, cleaning up...")

		// Stop LLM worker
		log.Info("Stopping LLM worker...")
		cancelWorker()
		llmWorker.Stop()

		// Shutdown HTTP server
		if err := app.Shutdown(); err != nil {
			log.Error(err, "Error during server shutdown")
		}

		// Close connections
		cache.Close()
		db.Close()
		os.Exit(0)
	}()

	log.Info(fmt.Sprintf("Starting LKC Backend on port %d...", config.AppConfig.Port))
	if err := app.Listen(fmt.Sprintf(":%d", config.AppConfig.Port)); err != nil {
		log.Error(err, fmt.Sprintf("%v", err))
		panic(err)
	}
}
