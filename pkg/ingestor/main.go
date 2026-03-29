package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/database"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/outbox"
	"github.com/franszhafran/lkc-back-end/lib/providers"
	"github.com/franszhafran/lkc-back-end/lib/storage"
	"github.com/franszhafran/lkc-back-end/pkg/ingestor/config"
	"github.com/franszhafran/lkc-back-end/pkg/ingestor/worker"
)

func main() {
	log.InitLogger()

	log.Info("Starting LKC Ingestor Worker (Outbox Pattern)...")

	if err := config.InitializeAppConfig(); err != nil {
		log.Error(err, "Failed to initialize config")
		panic(err)
	}

	// Initialize PostgreSQL
	db, err := database.InitializePostgres(config.GetPostgresConfig())
	if err != nil {
		log.Error(err, "Failed to connect to PostgreSQL")
		panic(err)
	}
	defer db.Close()
	log.Info("Connected to PostgreSQL")

	// Initialize Redis for event publishing
	redisCache, err := database.InitializeCache(config.GetCacheConfig())
	if err != nil {
		log.Error(err, "Failed to connect to Redis")
		panic(err)
	}
	log.Info("Connected to Redis")

	// Initialize event publisher
	eventPublisher := events.NewDocumentEventPublisher(redisCache.Write)

	// Initialize outbox service
	outboxService := outbox.NewOutboxService(db.GetDB())

	// Initialize SFTP storage provider for downloading files
	storageProvider := storage.NewSFTPStorage(
		config.AppConfig.SFTPHost,
		config.AppConfig.SFTPPort,
		config.AppConfig.SFTPUser,
		config.AppConfig.SFTPPassword,
		config.AppConfig.SFTPPrivateKey,
		config.AppConfig.StoragePath,
	)
	log.Info("Initialized SFTP storage provider")

	// Initialize LLM service client
	llmClient := providers.NewLLMServiceClient(
		config.AppConfig.AIServiceURL,
		config.AppConfig.AIServiceKey,
	)
	log.Info("Initialized LLM service client")

	// Initialize document worker
	documentWorker := worker.NewDocumentWorker(
		db.GetDB(),
		eventPublisher,
		storageProvider,
		llmClient,
	)

	// Initialize outbox worker
	outboxWorker := outbox.NewWorker(outboxService, 5*time.Second, 10)

	// Register document processing handler
	outboxWorker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		log.Info(fmt.Sprintf("Processing document from outbox: %s", aggregateID))
		return documentWorker.ProcessDocument(aggregateID)
	})

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("Received shutdown signal, cleaning up...")
		cancel()
		outboxWorker.Stop()
		db.Close()
		redisCache.Close()
		os.Exit(0)
	}()

	// Start outbox worker
	log.Info("Starting outbox worker...")
	outboxWorker.Start(ctx)
}
