package controller

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/dto"
)

// MockChatService is a mock implementation of ChatService
type MockChatService struct {
	mock.Mock
}

func (m *MockChatService) Create(req *dto.CreateChatRequest, userID uuid.UUID) (*dto.ChatResponse, error) {
	args := m.Called(req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChatResponse), args.Error(1)
}

func (m *MockChatService) GetByID(id uuid.UUID) (*dto.ChatResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChatResponse), args.Error(1)
}

func (m *MockChatService) List(query *dto.ListChatsQuery, userID uuid.UUID) (*dto.ListChatsResponse, error) {
	args := m.Called(query, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ListChatsResponse), args.Error(1)
}

func (m *MockChatService) Delete(id uuid.UUID, userID uuid.UUID) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockChatService) CreateMessage(chatID uuid.UUID, req *dto.CreateMessageRequest) (*dto.MessageResponse, error) {
	args := m.Called(chatID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.MessageResponse), args.Error(1)
}

func (m *MockChatService) ListMessages(chatID uuid.UUID, query *dto.ListMessagesQuery) (*dto.ListMessagesResponse, error) {
	args := m.Called(chatID, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ListMessagesResponse), args.Error(1)
}

func (m *MockChatService) CreateLLMTask(req *dto.LLMChatRequest) (uuid.UUID, error) {
	args := m.Called(req)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *MockChatService) GetLLMTaskStatus(taskID uuid.UUID) (*dto.LLMStatusData, error) {
	args := m.Called(taskID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.LLMStatusData), args.Error(1)
}

func (m *MockChatService) SendMessage(req *dto.SendMessageRequest, userID uuid.UUID) (*dto.SendMessageResponse, error) {
	args := m.Called(req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.SendMessageResponse), args.Error(1)
}

func (m *MockChatService) GetChatResult(taskID uuid.UUID) (*dto.ChatResultResponse, error) {
	args := m.Called(taskID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChatResultResponse), args.Error(1)
}

func (m *MockChatService) GetChatHistory(sessionID uuid.UUID, userID uuid.UUID) (*dto.ChatHistoryResponse, error) {
	args := m.Called(sessionID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChatHistoryResponse), args.Error(1)
}

func (m *MockChatService) ListChatSessions(userID uuid.UUID) (*dto.ListSessionsResponse, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ListSessionsResponse), args.Error(1)
}

func (m *MockChatService) DeleteChatSession(sessionID uuid.UUID, userID uuid.UUID) error {
	args := m.Called(sessionID, userID)
	return args.Error(0)
}
// Testing
func (m *MockChatService) UpdateChatSessionTitle(sessionID uuid.UUID, userID uuid.UUID, title string) error {
	args := m.Called(sessionID, userID, title)
	return args.Error(0)
}

// Helper function to create test app with middleware simulation
func setupTestApp(ctrl *ChatController) *fiber.App {
	app := fiber.New()

	chats := app.Group("/chats")

	// Mock JWT middleware
	mockJWT := func(c *fiber.Ctx) error {
		userIDHeader := c.Get("X-User-ID")
		if userIDHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing authorization header",
			})
		}

		userID, err := uuid.Parse(userIDHeader)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid user ID",
			})
		}

		c.Locals("user_id", userID)
		return c.Next()
	}

	// Register routes manually
	chats.Post("/", mockJWT, ctrl.CreateChat)
	chats.Get("/:id", ctrl.GetChat) // No auth for GET
	chats.Delete("/:id", mockJWT, ctrl.DeleteChat)
	chats.Get("/", mockJWT, ctrl.ListChats)
	chats.Post("/:id/messages", ctrl.CreateMessage) // No auth for message creation (public chats)
	chats.Get("/:id/messages", ctrl.ListMessages)   // No auth for listing messages

	return app
}

func TestChatController_CreateChat_Success(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	userID := uuid.New()
	req := dto.CreateChatRequest{
		Title: "Test Chat",
		Model: "gpt-4",
	}
	response := &dto.ChatResponse{
		ID:     uuid.New(),
		Title:  req.Title,
		UserID: userID,
		Model:  req.Model,
	}

	mockService.On("Create", mock.MatchedBy(func(r *dto.CreateChatRequest) bool {
		return r.Title == req.Title
	}), userID).Return(response, nil)

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/chats/", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-User-ID", userID.String())

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var result dto.ChatResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, response.ID, result.ID)
	assert.Equal(t, response.Title, result.Title)

	mockService.AssertExpectations(t)
}

func TestChatController_CreateChat_Unauthorized(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	req := dto.CreateChatRequest{
		Title: "Test Chat",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/chats/", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	// No X-User-ID header

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	mockService.AssertNotCalled(t, "Create")
}

func TestChatController_CreateChat_InvalidJSON(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	userID := uuid.New()

	httpReq := httptest.NewRequest("POST", "/chats/", bytes.NewReader([]byte("invalid json")))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-User-ID", userID.String())

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	mockService.AssertNotCalled(t, "Create")
}

func TestChatController_GetChat_Success(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	chatID := uuid.New()
	response := &dto.ChatResponse{
		ID:    chatID,
		Title: "Test Chat",
		Model: "gpt-4",
	}

	mockService.On("GetByID", chatID).Return(response, nil)

	httpReq := httptest.NewRequest("GET", "/chats/"+chatID.String(), nil)
	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result dto.ChatResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, chatID, result.ID)
	assert.Equal(t, response.Title, result.Title)

	mockService.AssertExpectations(t)
}

func TestChatController_GetChat_NotFound(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	chatID := uuid.New()
	mockService.On("GetByID", chatID).Return(nil, commons.NotFoundError)

	httpReq := httptest.NewRequest("GET", "/chats/"+chatID.String(), nil)
	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestChatController_GetChat_InvalidID(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	httpReq := httptest.NewRequest("GET", "/chats/invalid-uuid", nil)
	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	mockService.AssertNotCalled(t, "GetByID")
}

func TestChatController_DeleteChat_Success(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	userID := uuid.New()
	chatID := uuid.New()

	mockService.On("Delete", chatID, userID).Return(nil)

	httpReq := httptest.NewRequest("DELETE", "/chats/"+chatID.String(), nil)
	httpReq.Header.Set("X-User-ID", userID.String())

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusNoContent, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestChatController_DeleteChat_NotFound(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	userID := uuid.New()
	chatID := uuid.New()

	mockService.On("Delete", chatID, userID).Return(commons.NotFoundError)

	httpReq := httptest.NewRequest("DELETE", "/chats/"+chatID.String(), nil)
	httpReq.Header.Set("X-User-ID", userID.String())

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestChatController_DeleteChat_Forbidden(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	userID := uuid.New()
	chatID := uuid.New()

	mockService.On("Delete", chatID, userID).Return(commons.ForbiddenError)

	httpReq := httptest.NewRequest("DELETE", "/chats/"+chatID.String(), nil)
	httpReq.Header.Set("X-User-ID", userID.String())

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusForbidden, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestChatController_ListChats_Success(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	userID := uuid.New()
	response := &dto.ListChatsResponse{
		Data: []dto.ChatResponse{
			{
				ID:    uuid.New(),
				Title: "Chat 1",
			},
			{
				ID:    uuid.New(),
				Title: "Chat 2",
			},
		},
		Pagination: dto.PaginationResponse{
			Page:       1,
			Limit:      20,
			Total:      2,
			TotalPages: 1,
		},
	}

	mockService.On("List", mock.AnythingOfType("*dto.ListChatsQuery"), userID).Return(response, nil)

	httpReq := httptest.NewRequest("GET", "/chats/?page=1&limit=20", nil)
	httpReq.Header.Set("X-User-ID", userID.String())

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result dto.ListChatsResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result.Data, 2)
	assert.Equal(t, 2, result.Pagination.Total)

	mockService.AssertExpectations(t)
}

func TestChatController_CreateMessage_Success(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	chatID := uuid.New()
	req := dto.CreateMessageRequest{
		Role:    "user",
		Content: "Hello, world!",
	}
	response := &dto.MessageResponse{
		ID:      uuid.New(),
		ChatID:  chatID,
		Role:    req.Role,
		Content: req.Content,
	}

	mockService.On("CreateMessage", chatID, mock.MatchedBy(func(r *dto.CreateMessageRequest) bool {
		return r.Content == req.Content
	})).Return(response, nil)

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/chats/"+chatID.String()+"/messages", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var result dto.MessageResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, chatID, result.ChatID)
	assert.Equal(t, response.Content, result.Content)

	mockService.AssertExpectations(t)
}

func TestChatController_CreateMessage_InvalidChatID(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	req := dto.CreateMessageRequest{
		Role:    "user",
		Content: "Hello",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/chats/invalid-uuid/messages", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	mockService.AssertNotCalled(t, "CreateMessage")
}

func TestChatController_CreateMessage_InvalidJSON(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	chatID := uuid.New()

	httpReq := httptest.NewRequest("POST", "/chats/"+chatID.String()+"/messages", bytes.NewReader([]byte("invalid")))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	mockService.AssertNotCalled(t, "CreateMessage")
}

func TestChatController_ListMessages_Success(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	chatID := uuid.New()
	response := &dto.ListMessagesResponse{
		Data: []dto.MessageResponse{
			{
				ID:      uuid.New(),
				ChatID:  chatID,
				Role:    "user",
				Content: "Hello",
			},
			{
				ID:      uuid.New(),
				ChatID:  chatID,
				Role:    "assistant",
				Content: "Hi there!",
			},
		},
		Pagination: dto.PaginationResponse{
			Page:       1,
			Limit:      50,
			Total:      2,
			TotalPages: 1,
		},
	}

	mockService.On("ListMessages", chatID, mock.AnythingOfType("*dto.ListMessagesQuery")).Return(response, nil)

	httpReq := httptest.NewRequest("GET", "/chats/"+chatID.String()+"/messages", nil)
	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result dto.ListMessagesResponse
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result.Data, 2)
	assert.Equal(t, 2, result.Pagination.Total)

	mockService.AssertExpectations(t)
}

func TestChatController_ListMessages_InvalidChatID(t *testing.T) {
	mockService := new(MockChatService)
	ctrl := NewChatController(mockService)
	app := setupTestApp(ctrl)

	httpReq := httptest.NewRequest("GET", "/chats/invalid-uuid/messages", nil)
	resp, _ := app.Test(httpReq)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	mockService.AssertNotCalled(t, "ListMessages")
}
