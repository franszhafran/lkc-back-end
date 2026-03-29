package service

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/dto"
)

// MockChatRepository is a mock implementation of ChatRepository
type MockChatRepository struct {
	mock.Mock
}

func (m *MockChatRepository) Create(chat *models.Chat) error {
	args := m.Called(chat)
	return args.Error(0)
}

func (m *MockChatRepository) GetByID(id uuid.UUID) (*models.Chat, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Chat), args.Error(1)
}

func (m *MockChatRepository) List(page, limit int, userID *uuid.UUID, search string) ([]models.Chat, int64, error) {
	args := m.Called(page, limit, userID, search)
	return args.Get(0).([]models.Chat), args.Get(1).(int64), args.Error(2)
}

func (m *MockChatRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

// Testing
func (m *MockChatRepository) UpdateTitle(id uuid.UUID, title string) error {
	args := m.Called(id, title)
	return args.Error(0)
}

func (m *MockChatRepository) AttachDocuments(chatID uuid.UUID, documentIDs []uuid.UUID) error {
	args := m.Called(chatID, documentIDs)
	return args.Error(0)
}

func (m *MockChatRepository) CreateMessage(message *models.ChatMessage) error {
	args := m.Called(message)
	return args.Error(0)
}

func (m *MockChatRepository) GetMessageByID(id uuid.UUID) (*models.ChatMessage, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ChatMessage), args.Error(1)
}

func (m *MockChatRepository) ListMessages(chatID uuid.UUID, page, limit int, after *uuid.UUID) ([]models.ChatMessage, int64, error) {
	args := m.Called(chatID, page, limit, after)
	return args.Get(0).([]models.ChatMessage), args.Get(1).(int64), args.Error(2)
}

func TestChatService_Create_Success(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	userID := uuid.New()
	req := &dto.CreateChatRequest{
		Title: "Test Chat",
		Model: "gpt-4",
	}

	mockRepo.On("Create", mock.MatchedBy(func(c *models.Chat) bool {
		return c.Title == "Test Chat" && c.UserID == userID
	})).Return(nil)

	response, err := service.Create(req, userID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, req.Title, response.Title)
	assert.Equal(t, userID, response.UserID)
	assert.Equal(t, req.Model, response.Model)

	mockRepo.AssertExpectations(t)
}

func TestChatService_Create_WithDocuments(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	userID := uuid.New()
	docID1 := uuid.New()
	docID2 := uuid.New()
	req := &dto.CreateChatRequest{
		Title:       "Test Chat",
		Model:       "gpt-4",
		DocumentIDs: []uuid.UUID{docID1, docID2},
	}

	mockRepo.On("Create", mock.Anything).Return(nil)
	mockRepo.On("AttachDocuments", mock.Anything, req.DocumentIDs).Return(nil)

	response, err := service.Create(req, userID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, req.DocumentIDs, response.DocumentIDs)

	mockRepo.AssertExpectations(t)
}

func TestChatService_Create_AttachDocumentsFails(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	userID := uuid.New()
	docID := uuid.New()
	req := &dto.CreateChatRequest{
		Title:       "Test Chat",
		Model:       "gpt-4",
		DocumentIDs: []uuid.UUID{docID},
	}

	mockRepo.On("Create", mock.Anything).Return(nil)
	mockRepo.On("AttachDocuments", mock.Anything, mock.Anything).Return(errors.New("attach failed"))

	response, err := service.Create(req, userID)
	assert.Error(t, err)
	assert.Nil(t, response)

	mockRepo.AssertExpectations(t)
}

func TestChatService_GetByID_Success(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	userID := uuid.New()
	docID := uuid.New()
	chat := &models.Chat{
		ID:     chatID,
		Title:  "Test Chat",
		UserID: userID,
		ChatDocuments: []models.ChatDocument{
			{
				DocumentID: docID,
			},
		},
	}

	mockRepo.On("GetByID", chatID).Return(chat, nil)

	response, err := service.GetByID(chatID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, chatID, response.ID)
	assert.Equal(t, "Test Chat", response.Title)
	assert.Len(t, response.DocumentIDs, 1)
	assert.Equal(t, docID, response.DocumentIDs[0])

	mockRepo.AssertExpectations(t)
}

func TestChatService_GetByID_NotFound(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	mockRepo.On("GetByID", chatID).Return(nil, errors.New("not found"))

	response, err := service.GetByID(chatID)
	assert.Error(t, err)
	assert.Equal(t, commons.NotFoundError, err)
	assert.Nil(t, response)

	mockRepo.AssertExpectations(t)
}

func TestChatService_List_Success(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	userID := uuid.New()
	chats := []models.Chat{
		{
			ID:     uuid.New(),
			Title:  "Chat 1",
			UserID: userID,
		},
		{
			ID:     uuid.New(),
			Title:  "Chat 2",
			UserID: userID,
		},
	}

	query := &dto.ListChatsQuery{
		Page:  1,
		Limit: 20,
	}

	mockRepo.On("List", 1, 20, &userID, "").Return(chats, int64(2), nil)

	response, err := service.List(query, userID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, 2, response.Pagination.Total)
	assert.Equal(t, 1, response.Pagination.TotalPages)

	mockRepo.AssertExpectations(t)
}

func TestChatService_List_DefaultPagination(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	userID := uuid.New()
	query := &dto.ListChatsQuery{}

	mockRepo.On("List", 1, 20, &userID, "").Return([]models.Chat{}, int64(0), nil)

	response, err := service.List(query, userID)
	assert.NoError(t, err)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 20, response.Pagination.Limit)

	mockRepo.AssertExpectations(t)
}

func TestChatService_List_WithFilters(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	userID := uuid.New()
	filterUserID := uuid.New()
	query := &dto.ListChatsQuery{
		Page:   1,
		Limit:  10,
		UserID: filterUserID.String(),
		Search: "test",
	}

	mockRepo.On("List", 1, 10, &filterUserID, "test").Return([]models.Chat{}, int64(0), nil)

	response, err := service.List(query, userID)
	assert.NoError(t, err)
	assert.NotNil(t, response)

	mockRepo.AssertExpectations(t)
}

func TestChatService_Delete_Success(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	userID := uuid.New()
	chat := &models.Chat{
		ID:     chatID,
		Title:  "Test Chat",
		UserID: userID,
	}

	mockRepo.On("GetByID", chatID).Return(chat, nil)
	mockRepo.On("Delete", chatID).Return(nil)

	err := service.Delete(chatID, userID)
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestChatService_Delete_NotOwner(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	ownerID := uuid.New()
	otherUserID := uuid.New()
	chat := &models.Chat{
		ID:     chatID,
		Title:  "Test Chat",
		UserID: ownerID,
	}

	mockRepo.On("GetByID", chatID).Return(chat, nil)

	err := service.Delete(chatID, otherUserID)
	assert.Error(t, err)
	assert.Equal(t, commons.ForbiddenError, err)

	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Delete")
}

func TestChatService_Delete_NotFound(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	userID := uuid.New()

	mockRepo.On("GetByID", chatID).Return(nil, errors.New("not found"))

	err := service.Delete(chatID, userID)
	assert.Error(t, err)
	assert.Equal(t, commons.NotFoundError, err)

	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Delete")
}

func TestChatService_CreateMessage_Success(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	chat := &models.Chat{
		ID:    chatID,
		Title: "Test Chat",
	}
	req := &dto.CreateMessageRequest{
		Role:    "user",
		Content: "Hello, world!",
	}

	mockRepo.On("GetByID", chatID).Return(chat, nil)
	mockRepo.On("CreateMessage", mock.MatchedBy(func(m *models.ChatMessage) bool {
		return m.ChatID == chatID && m.Role == "user" && m.Content == "Hello, world!"
	})).Return(nil)

	response, err := service.CreateMessage(chatID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, chatID, response.ChatID)
	assert.Equal(t, req.Role, response.Role)
	assert.Equal(t, req.Content, response.Content)

	mockRepo.AssertExpectations(t)
}

func TestChatService_CreateMessage_ChatNotFound(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	req := &dto.CreateMessageRequest{
		Role:    "user",
		Content: "Hello, world!",
	}

	mockRepo.On("GetByID", chatID).Return(nil, errors.New("not found"))

	response, err := service.CreateMessage(chatID, req)
	assert.Error(t, err)
	assert.Equal(t, commons.NotFoundError, err)
	assert.Nil(t, response)

	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "CreateMessage")
}

func TestChatService_ListMessages_Success(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	now := time.Now()
	messages := []models.ChatMessage{
		{
			ID:        uuid.New(),
			ChatID:    chatID,
			Role:      "user",
			Content:   "Hello",
			CreatedAt: now,
		},
		{
			ID:        uuid.New(),
			ChatID:    chatID,
			Role:      "assistant",
			Content:   "Hi there!",
			CreatedAt: now.Add(1 * time.Second),
		},
	}

	query := &dto.ListMessagesQuery{
		Page:  1,
		Limit: 50,
	}

	mockRepo.On("ListMessages", chatID, 1, 50, (*uuid.UUID)(nil)).Return(messages, int64(2), nil)

	response, err := service.ListMessages(chatID, query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, 2, response.Pagination.Total)
	assert.Equal(t, 1, response.Pagination.TotalPages)

	mockRepo.AssertExpectations(t)
}

func TestChatService_ListMessages_DefaultPagination(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	query := &dto.ListMessagesQuery{}

	mockRepo.On("ListMessages", chatID, 1, 50, (*uuid.UUID)(nil)).Return([]models.ChatMessage{}, int64(0), nil)

	response, err := service.ListMessages(chatID, query)
	assert.NoError(t, err)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 50, response.Pagination.Limit)

	mockRepo.AssertExpectations(t)
}

func TestChatService_ListMessages_WithAfterFilter(t *testing.T) {
	mockRepo := new(MockChatRepository)
	service := NewChatService(mockRepo)

	chatID := uuid.New()
	afterID := uuid.New()
	query := &dto.ListMessagesQuery{
		Page:  1,
		Limit: 50,
		After: afterID.String(),
	}

	mockRepo.On("ListMessages", chatID, 1, 50, &afterID).Return([]models.ChatMessage{}, int64(0), nil)

	response, err := service.ListMessages(chatID, query)
	assert.NoError(t, err)
	assert.NotNil(t, response)

	mockRepo.AssertExpectations(t)
}
