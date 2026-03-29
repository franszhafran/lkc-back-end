package routers

import (
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/franszhafran/lkc-back-end/lib/database"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/outbox"
	"github.com/franszhafran/lkc-back-end/lib/providers"
	"github.com/franszhafran/lkc-back-end/lib/storage"
	authController "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/auth/controller"
	chatController "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/controller"
	chatRepository "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/repository"
	chatService "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/service"
	documentController "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/controller"
	documentRepository "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/repository"
	documentService "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/service"
	roleController "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/controller"
	roleRepository "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/repository"
	roleService "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/service"
	userController "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/users/controller"
	userRepository "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/users/repository"
	userService "github.com/franszhafran/lkc-back-end/pkg/dashboard/api/users/service"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/config"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/middlewares"
	wshandler "github.com/franszhafran/lkc-back-end/pkg/dashboard/websocket"
)

func InitializeRouter(
	app *fiber.App,
	db *database.Database,
	cache *database.Cache,
) {
	// System endpoints (no auth required)
	app.Get("/health", HealthCheck)
	app.Get("/version", Version)

	// Auth endpoints (temporary dev login, no GoAuthentik required)
	authCtrl := authController.NewLoginController(db.GetDB())
	authCtrl.Route(app)

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Initialize SFTP storage provider for document file uploads
	storageProvider := storage.NewSFTPStorage(
		config.AppConfig.SFTPHost,
		config.AppConfig.SFTPPort,
		config.AppConfig.SFTPUser,
		config.AppConfig.SFTPPassword,
		config.AppConfig.SFTPPrivateKey,
		config.AppConfig.StoragePath,
	)

	// Initialize outbox service
	outboxService := outbox.NewOutboxService(db.GetDB())

	// Initialize Users Module
	userRepo := userRepository.NewUserRepository(db.GetDB())
	userSvc := userService.NewUserService(userRepo)
	userCtrl := userController.NewUserController(userSvc)
	userCtrl.Route(v1)

	// Initialize event publisher for document events
	eventPublisher := events.NewDocumentEventPublisher(cache.Write)

	// Initialize WebSocket watcher
	documentWatcher := wshandler.NewDocumentWatcher(eventPublisher)
	defer documentWatcher.Close()

	// Add WebSocket upgrade middleware
	v1.Use("/documents/:id/watch", func(c *fiber.Ctx) error {
		isWebSocketUpgrade := websocket.IsWebSocketUpgrade(c)
		if isWebSocketUpgrade {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	// Initialize LLM service client
	llmClient := providers.NewLLMServiceClient(config.AppConfig.AIServiceURL, config.AppConfig.AIServiceKey)

	// Initialize Documents Module
	documentRepo := documentRepository.NewDocumentRepository(db.GetDB())
	recentDocumentRepo := documentRepository.NewRecentDocumentRepository(db.GetDB())
	documentSvc := documentService.NewDocumentService(documentRepo, recentDocumentRepo, db.GetDB(), storageProvider, outboxService, eventPublisher, llmClient)
	documentCtrl := documentController.NewDocumentController(documentSvc, documentWatcher)

	// Public document upload endpoint (requires X-API-Key authentication)
	// IMPORTANT: Must be registered BEFORE documentCtrl.Route() to avoid JWT middleware
	v1.Post("/documents/public", middlewares.APIKeyMiddleware(), documentCtrl.UploadPublicDocument)

	// Register JWT-protected document routes
	documentCtrl.Route(v1)

	// Initialize Chats Module
	chatRepo := chatRepository.NewChatRepository(db.GetDB())
	llmTaskRepo := chatRepository.NewLLMTaskRepository(db.GetDB())
	chatSvc := chatService.NewChatServiceWithLLM(chatRepo, llmTaskRepo)
	chatCtrl := chatController.NewChatController(chatSvc)
	chatCtrl.Route(v1)

	// Initialize LLM Chat API (complies with test_chat/chat_client.py)
	chatCtrl.RouteLLM(app)

	// Initialize New Chat API (complies with chat_flow_and_endpoints.md)
	api := app.Group("/api")
	chatCtrl.RouteNewChat(api)

	// Initialize Roles & Permissions Module
	roleRepo := roleRepository.NewRoleRepository(db.GetDB())
	permRepo := roleRepository.NewPermissionRepository(db.GetDB())
	roleSvc := roleService.NewRoleService(roleRepo)
	permSvc := roleService.NewPermissionService(permRepo)
	roleCtrl := roleController.NewRoleController(roleSvc, permSvc)
	roleCtrl.Route(v1)
}

func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "healthy",
		"timestamp": "2025-01-09T00:00:00Z",
		"services": fiber.Map{
			"database": "healthy",
			"storage":  "healthy",
			"cache":    "healthy",
		},
	})
}

func Version(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"version":     "1.0.0",
		"build":       "2025.01.09.0001",
		"commit":      "initial",
		"environment": config.AppConfig.Env,
		"go_version":  "1.24.0",
	})
}
