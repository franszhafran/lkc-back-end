package controller

import (
	"strings"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/service"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/middlewares"
)

type ChatController struct {
	service service.ChatService
}

func NewChatController(service service.ChatService) *ChatController {
	return &ChatController{service: service}
}

func (ctrl *ChatController) Route(router fiber.Router) {
	chats := router.Group("/chats", middlewares.JWTAuthMiddleware())

	chats.Post("/", ctrl.CreateChat)
	chats.Get("/:id", ctrl.GetChat)
	chats.Delete("/:id", ctrl.DeleteChat)
	chats.Get("/", ctrl.ListChats)

	// Message endpoints
	chats.Post("/:id/messages", ctrl.CreateMessage)
	chats.Get("/:id/messages", ctrl.ListMessages)
}

// RouteLLM sets up the LLM chat API routes (complies with test_chat/chat_client.py)
func (ctrl *ChatController) RouteLLM(router fiber.Router) {
	llm := router.Group("/llm")

	// LLM Chat endpoints - NO authentication required (as per test_chat expectations)
	llm.Post("/chat", ctrl.CreateLLMChat)
	llm.Get("/chat/status/:task_id", ctrl.GetLLMChatStatus)
}

func (ctrl *ChatController) CreateChat(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	var req dto.CreateChatRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.Create(&req, userID)
	if err != nil {
		log.Error(err, "Failed to create chat")
		return middlewares.ErrorHandler(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func (ctrl *ChatController) GetChat(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.GetByID(id)
	if err != nil {
		log.Error(err, "Failed to get chat")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *ChatController) DeleteChat(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if err := ctrl.service.Delete(id, userID); err != nil {
		log.Error(err, "Failed to delete chat")
		return middlewares.ErrorHandler(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (ctrl *ChatController) ListChats(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	var query dto.ListChatsQuery
	if err := c.QueryParser(&query); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.List(&query, userID)
	if err != nil {
		log.Error(err, "Failed to list chats")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *ChatController) CreateMessage(c *fiber.Ctx) error {
	idStr := c.Params("id")
	chatID, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	var req dto.CreateMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.CreateMessage(chatID, &req)
	if err != nil {
		log.Error(err, "Failed to create message")
		return middlewares.ErrorHandler(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func (ctrl *ChatController) ListMessages(c *fiber.Ctx) error {
	idStr := c.Params("id")
	chatID, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	var query dto.ListMessagesQuery
	if err := c.QueryParser(&query); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.ListMessages(chatID, &query)
	if err != nil {
		log.Error(err, "Failed to list messages")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

// CreateLLMChat handles POST /llm/chat - creates an async LLM chat task
func (ctrl *ChatController) CreateLLMChat(c *fiber.Ctx) error {
	var req dto.LLMChatRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.LLMChatResponse{
			Success: false,
			Message: "Invalid request body",
		})
	}

	taskID, err := ctrl.service.CreateLLMTask(&req)
	if err != nil {
		log.Error(err, "Failed to create LLM task")
		return c.Status(fiber.StatusInternalServerError).JSON(dto.LLMChatResponse{
			Success: false,
			Message: "Failed to create chat task",
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.LLMChatResponse{
		Success: true,
		Data: map[string]interface{}{
			"task_id": taskID.String(),
		},
	})
}

// GetLLMChatStatus handles GET /llm/chat/status/:task_id - polls task status
func (ctrl *ChatController) GetLLMChatStatus(c *fiber.Ctx) error {
	taskIDStr := c.Params("task_id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.LLMStatusResponse{
			Success: false,
			Message: "Invalid task ID",
		})
	}

	statusData, err := ctrl.service.GetLLMTaskStatus(taskID)
	if err != nil {
		log.Error(err, "Failed to get task status")
		return c.Status(fiber.StatusNotFound).JSON(dto.LLMStatusResponse{
			Success: false,
			Message: "Task not found",
		})
	}

	// Build response data map based on status
	responseData := map[string]interface{}{
		"status": statusData.Status,
	}

	if statusData.Result != nil {
		responseData["result"] = statusData.Result
	}

	if statusData.Error != "" {
		responseData["error"] = statusData.Error
	}

	return c.Status(fiber.StatusOK).JSON(dto.LLMStatusResponse{
		Success: true,
		Data:    responseData,
	})
}

// RouteNewChat sets up the new chat API routes (chat_flow_and_endpoints.md)
func (ctrl *ChatController) RouteNewChat(router fiber.Router) {
	chat := router.Group("/chat", middlewares.JWTAuthMiddleware())

	// 1. POST /api/chat/message - Send chat message
	chat.Post("/message", ctrl.SendChatMessage)

	// 2. GET /api/chat/result?task_id=xxx - Poll chat result
	chat.Get("/result", ctrl.GetChatResultByQuery)

	// 3. GET /api/chat/session/:session_id - Get chat history
	chat.Get("/session/:session_id", ctrl.GetSessionHistory)

	// 4. GET /api/chat/sessions - List chat sessions
	chat.Get("/sessions", ctrl.ListSessions)

	// 5. DELETE /api/chat/session/:session_id - Delete session
	chat.Delete("/session/:session_id", ctrl.DeleteSession)

	// 6. PATCH /api/chat/session/:session_id - Rename session
	chat.Patch("/session/:session_id", ctrl.UpdateSessionTitle)
}

// 1. SendChatMessage handles POST /api/chat/message
func (ctrl *ChatController) SendChatMessage(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	var req dto.SendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.SendMessage(&req, userID)
	if err != nil {
		log.Error(err, "Failed to send message")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

// 2. GetChatResultByQuery handles GET /api/chat/result?task_id=xxx
func (ctrl *ChatController) GetChatResultByQuery(c *fiber.Ctx) error {
	taskIDStr := c.Query("task_id")
	if taskIDStr == "" {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.GetChatResult(taskID)
	if err != nil {
		log.Error(err, "Failed to get chat result")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

// 3. GetSessionHistory handles GET /api/chat/session/:session_id
func (ctrl *ChatController) GetSessionHistory(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	sessionIDStr := c.Params("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.GetChatHistory(sessionID, userID)
	if err != nil {
		log.Error(err, "Failed to get chat history")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

// 4. ListSessions handles GET /api/chat/sessions
func (ctrl *ChatController) ListSessions(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	result, err := ctrl.service.ListChatSessions(userID)
	if err != nil {
		log.Error(err, "Failed to list chat sessions")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

// 5. DeleteSession handles DELETE /api/chat/session/:session_id
func (ctrl *ChatController) DeleteSession(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	sessionIDStr := c.Params("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if err := ctrl.service.DeleteChatSession(sessionID, userID); err != nil {
		log.Error(err, "Failed to delete chat session")
		return middlewares.ErrorHandler(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// 6. UpdateSessionTitle handles PATCH /api/chat/session/:session_id
func (ctrl *ChatController) UpdateSessionTitle(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	sessionIDStr := c.Params("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	var req dto.UpdateSessionTitleRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if err := ctrl.service.UpdateChatSessionTitle(sessionID, userID, title); err != nil {
		log.Error(err, "Failed to update chat session title")
		return middlewares.ErrorHandler(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
