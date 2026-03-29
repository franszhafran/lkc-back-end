package service

import (
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/repository"
)

type ChatService interface {
	Create(req *dto.CreateChatRequest, userID uuid.UUID) (*dto.ChatResponse, error)
	GetByID(id uuid.UUID) (*dto.ChatResponse, error)
	List(query *dto.ListChatsQuery, userID uuid.UUID) (*dto.ListChatsResponse, error)
	Delete(id uuid.UUID, userID uuid.UUID) error

	CreateMessage(chatID uuid.UUID, req *dto.CreateMessageRequest) (*dto.MessageResponse, error)
	ListMessages(chatID uuid.UUID, query *dto.ListMessagesQuery) (*dto.ListMessagesResponse, error)

	// LLM Chat API methods
	CreateLLMTask(req *dto.LLMChatRequest) (uuid.UUID, error)
	GetLLMTaskStatus(taskID uuid.UUID) (*dto.LLMStatusData, error)

	// New Chat API methods (chat_flow_and_endpoints.md)
	SendMessage(req *dto.SendMessageRequest, userID uuid.UUID) (*dto.SendMessageResponse, error)
	GetChatResult(taskID uuid.UUID) (*dto.ChatResultResponse, error)
	GetChatHistory(sessionID uuid.UUID, userID uuid.UUID) (*dto.ChatHistoryResponse, error)
	ListChatSessions(userID uuid.UUID) (*dto.ListSessionsResponse, error)
	DeleteChatSession(sessionID uuid.UUID, userID uuid.UUID) error
	UpdateChatSessionTitle(sessionID uuid.UUID, userID uuid.UUID, title string) error
}

type chatService struct {
	repo        repository.ChatRepository
	llmTaskRepo repository.LLMTaskRepository
}

func NewChatService(repo repository.ChatRepository) ChatService {
	return &chatService{repo: repo}
}

func NewChatServiceWithLLM(repo repository.ChatRepository, llmTaskRepo repository.LLMTaskRepository) ChatService {
	return &chatService{
		repo:        repo,
		llmTaskRepo: llmTaskRepo,
	}
}

func (s *chatService) Create(req *dto.CreateChatRequest, userID uuid.UUID) (*dto.ChatResponse, error) {
	chat := &models.Chat{
		Title:  req.Title,
		UserID: userID,
		Model:  req.Model,
	}

	if err := s.repo.Create(chat); err != nil {
		return nil, err
	}

	// Attach documents if provided
	hasDocumentIDs := len(req.DocumentIDs) > 0
	if hasDocumentIDs {
		if err := s.repo.AttachDocuments(chat.ID, req.DocumentIDs); err != nil {
			return nil, err
		}
	}

	return s.toResponse(chat, req.DocumentIDs), nil
}

func (s *chatService) GetByID(id uuid.UUID) (*dto.ChatResponse, error) {
	chat, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	// Extract document IDs from chat documents
	var documentIDs []uuid.UUID
	hasChatDocuments := len(chat.ChatDocuments) > 0
	if hasChatDocuments {
		documentIDs = make([]uuid.UUID, len(chat.ChatDocuments))
		for i, cd := range chat.ChatDocuments {
			documentIDs[i] = cd.DocumentID
		}
	}

	return s.toResponse(chat, documentIDs), nil
}

func (s *chatService) List(query *dto.ListChatsQuery, userID uuid.UUID) (*dto.ListChatsResponse, error) {
	shouldDefaultPage := query.Page == 0
	if shouldDefaultPage {
		query.Page = 1
	}

	shouldDefaultLimit := query.Limit == 0
	if shouldDefaultLimit {
		query.Limit = 20
	}

	var filterUserID *uuid.UUID
	hasUserIDFilter := query.UserID != ""
	if hasUserIDFilter {
		id, err := uuid.Parse(query.UserID)
		if err == nil {
			filterUserID = &id
		}
	} else {
		// Default to current user
		filterUserID = &userID
	}

	chats, total, err := s.repo.List(query.Page, query.Limit, filterUserID, query.Search)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ChatResponse, len(chats))
	for i, chat := range chats {
		responses[i] = *s.toResponse(&chat, nil)
	}

	totalPages := int(total) / query.Limit
	hasRemainder := int(total)%query.Limit != 0
	if hasRemainder {
		totalPages++
	}

	return &dto.ListChatsResponse{
		Data: responses,
		Pagination: dto.PaginationResponse{
			Page:       query.Page,
			Limit:      query.Limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}

func (s *chatService) Delete(id uuid.UUID, userID uuid.UUID) error {
	chat, err := s.repo.GetByID(id)
	if err != nil {
		return commons.NotFoundError
	}

	// Check ownership
	isNotOwner := chat.UserID != userID
	if isNotOwner {
		return commons.ForbiddenError
	}

	return s.repo.Delete(id)
}

func (s *chatService) CreateMessage(chatID uuid.UUID, req *dto.CreateMessageRequest) (*dto.MessageResponse, error) {
	// Verify chat exists
	_, err := s.repo.GetByID(chatID)
	if err != nil {
		return nil, commons.NotFoundError
	}

	message := &models.ChatMessage{
		ChatID:  chatID,
		Role:    req.Role,
		Content: req.Content,
	}

	if err := s.repo.CreateMessage(message); err != nil {
		return nil, err
	}

	return s.toMessageResponse(message), nil
}

func (s *chatService) ListMessages(chatID uuid.UUID, query *dto.ListMessagesQuery) (*dto.ListMessagesResponse, error) {
	shouldDefaultPage := query.Page == 0
	if shouldDefaultPage {
		query.Page = 1
	}

	shouldDefaultLimit := query.Limit == 0
	if shouldDefaultLimit {
		query.Limit = 50
	}

	var after *uuid.UUID
	hasAfterFilter := query.After != ""
	if hasAfterFilter {
		id, err := uuid.Parse(query.After)
		if err == nil {
			after = &id
		}
	}

	messages, total, err := s.repo.ListMessages(chatID, query.Page, query.Limit, after)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.MessageResponse, len(messages))
	for i, msg := range messages {
		responses[i] = *s.toMessageResponse(&msg)
	}

	totalPages := int(total) / query.Limit
	hasRemainder := int(total)%query.Limit != 0
	if hasRemainder {
		totalPages++
	}

	return &dto.ListMessagesResponse{
		Data: responses,
		Pagination: dto.PaginationResponse{
			Page:       query.Page,
			Limit:      query.Limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}

func (s *chatService) toResponse(chat *models.Chat, documentIDs []uuid.UUID) *dto.ChatResponse {
	return &dto.ChatResponse{
		ID:          chat.ID,
		Title:       chat.Title,
		UserID:      chat.UserID,
		DocumentIDs: documentIDs,
		Model:       chat.Model,
		Settings:    chat.Settings,
		CreatedAt:   chat.CreatedAt,
		UpdatedAt:   chat.UpdatedAt,
	}
}

func (s *chatService) toMessageResponse(message *models.ChatMessage) *dto.MessageResponse {
	return &dto.MessageResponse{
		ID:        message.ID,
		ChatID:    message.ChatID,
		Role:      message.Role,
		Content:   message.Content,
		Metadata:  message.Metadata,
		CreatedAt: message.CreatedAt,
	}
}

// CreateLLMTask creates a new LLM chat task and returns the task ID
func (s *chatService) CreateLLMTask(req *dto.LLMChatRequest) (uuid.UUID, error) {
	// Convert public_document_ids strings to UUIDs where applicable
	privateDocIDs := models.JSONArray(req.PrivateDocumentIDs)
	publicDocIDs := models.JSONStringArray(req.PublicDocumentIDs)

	task := &models.LLMChatTask{
		Query:              req.Query,
		PrivateDocumentIDs: privateDocIDs,
		PublicDocumentIDs:  publicDocIDs,
		Status:             "pending",
	}

	if err := s.llmTaskRepo.Create(task); err != nil {
		return uuid.Nil, err
	}

	// TODO: Enqueue task for processing using outbox pattern or worker queue
	// This would trigger the actual LLM processing asynchronously

	return task.ID, nil
}

// GetLLMTaskStatus retrieves the status of an LLM chat task
func (s *chatService) GetLLMTaskStatus(taskID uuid.UUID) (*dto.LLMStatusData, error) {
	task, err := s.llmTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, commons.NotFoundError
	}

	statusData := &dto.LLMStatusData{
		Status: task.Status,
	}

	if task.Status == "completed" && task.Result != nil {
		// Convert models.LLMTaskResult to dto.LLMResult
		sources := make([]dto.LLMSource, len(task.Result.Sources))
		for i, src := range task.Result.Sources {
			sources[i] = dto.LLMSource{
				DocumentName: src.DocumentName,
				Score:        src.Score,
				Content:      src.Content,
			}
		}

		webSources := make([]dto.LLMWebSource, len(task.Result.WebSources))
		for i, src := range task.Result.WebSources {
			webSources[i] = dto.LLMWebSource{
				Title: src.Title,
				URL:   src.URL,
			}
		}

		statusData.Result = &dto.LLMResult{
			Answer:     task.Result.Answer,
			Sources:    sources,
			WebSources: webSources,
			Metadata: dto.LLMMetadata{
				NumInternalResults: task.Result.Metadata.NumInternalResults,
				NumWebResults:      task.Result.Metadata.NumWebResults,
				WebSearchTriggered: task.Result.Metadata.WebSearchTriggered,
				ProcessingTime:     task.Result.Metadata.ProcessingTime,
				HydeAnswer:         task.Result.Metadata.HydeAnswer,
			},
		}
	}

	if task.Status == "error" && task.Error != nil {
		statusData.Error = *task.Error
	}

	return statusData, nil
}

// SendMessage implements the new chat flow: POST /api/chat/message
func (s *chatService) SendMessage(req *dto.SendMessageRequest, userID uuid.UUID) (*dto.SendMessageResponse, error) {
	var sessionID uuid.UUID
	var err error

	// Check if session exists or create new one
	if req.SessionID != nil {
		// Verify session exists and belongs to user
		chat, err := s.repo.GetByID(*req.SessionID)
		if err != nil {
			return nil, commons.NotFoundError
		}
		if chat.UserID != userID {
			return nil, commons.ForbiddenError
		}
		sessionID = *req.SessionID
	} else {
		// Create new session with first query as title (truncated to 100 chars)
		title := req.Query
		if len(title) > 100 {
			title = title[:97] + "..."
		}

		chat := &models.Chat{
			Title:  title,
			UserID: userID,
			Model:  "default", // Or from request if needed
		}

		if err := s.repo.Create(chat); err != nil {
			return nil, err
		}
		sessionID = chat.ID
	}

	// Store user message
	userMessage := &models.ChatMessage{
		ChatID:  sessionID,
		Role:    "user",
		Content: req.Query,
	}
	if err := s.repo.CreateMessage(userMessage); err != nil {
		return nil, err
	}

	// Create LLM task for processing
	// Convert request to LLM task format
	privateDocIDs := models.JSONArray(req.PrivateDocumentIDs)
	publicDocIDs := models.JSONStringArray(req.PublicDocumentIDs)

	// Load chat history and concatenate for context
	messages, _, err := s.repo.ListMessages(sessionID, 1, 100, nil)
	if err != nil {
		return nil, err
	}

	// Build conversation history prompt
	historyPrompt := ""
	for _, msg := range messages {
		historyPrompt += msg.Role + ": " + msg.Content + "\n"
	}

	// Combine history with new query
	fullQuery := historyPrompt + "user: " + req.Query

	task := &models.LLMChatTask{
		ChatID:             &sessionID,
		Query:              fullQuery,
		PrivateDocumentIDs: privateDocIDs,
		PublicDocumentIDs:  publicDocIDs,
		Status:             "pending",
		AssistantSaved:     false,
	}

	if err := s.llmTaskRepo.Create(task); err != nil {
		return nil, err
	}

	return &dto.SendMessageResponse{
		SessionID: sessionID,
		TaskID:    task.ID,
	}, nil
}

// GetChatResult polls for chat task result: GET /api/chat/result?task_id=xxx
func (s *chatService) GetChatResult(taskID uuid.UUID) (*dto.ChatResultResponse, error) {
	task, err := s.llmTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, commons.NotFoundError
	}

	response := &dto.ChatResultResponse{
		Status: task.Status,
	}

	if task.Status == "completed" && task.Result != nil {
		response.Content = task.Result.Answer

		// Save assistant message to chat session if not already saved
		if task.ChatID != nil && !task.AssistantSaved {
			assistantMessage := &models.ChatMessage{
				ChatID:  *task.ChatID,
				Role:    "assistant",
				Content: task.Result.Answer,
			}
			if err := s.repo.CreateMessage(assistantMessage); err == nil {
				// Mark as saved (ignore error if update fails, message is saved)
				s.llmTaskRepo.UpdateAssistantSaved(task.ID)
			}
		}
	} else if task.Status == "processing" {
		// Could return partial content if available
		response.Content = ""
	} else if task.Status == "error" && task.Error != nil {
		response.Content = *task.Error
	}

	return response, nil
}

// GetChatHistory retrieves chat session history: GET /api/chat/session/{session_id}
func (s *chatService) GetChatHistory(sessionID uuid.UUID, userID uuid.UUID) (*dto.ChatHistoryResponse, error) {
	// Verify session exists and belongs to user
	chat, err := s.repo.GetByID(sessionID)
	if err != nil {
		return nil, commons.NotFoundError
	}

	if chat.UserID != userID {
		return nil, commons.ForbiddenError
	}

	// Get all messages for this session
	messages, _, err := s.repo.ListMessages(sessionID, 1, 1000, nil)
	if err != nil {
		return nil, err
	}

	historyMessages := make([]dto.ChatHistoryMessage, len(messages))
	for i, msg := range messages {
		historyMessages[i] = dto.ChatHistoryMessage{
			Role:      msg.Role,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt,
		}
	}

	return &dto.ChatHistoryResponse{
		SessionID: sessionID,
		Messages:  historyMessages,
	}, nil
}

// ListChatSessions lists all user chat sessions: GET /api/chat/sessions
func (s *chatService) ListChatSessions(userID uuid.UUID) (*dto.ListSessionsResponse, error) {
	// Get all chats for user
	chats, _, err := s.repo.List(1, 1000, &userID, "")
	if err != nil {
		return nil, err
	}

	summaries := make([]dto.ChatSessionSummary, len(chats))
	for i, chat := range chats {
		// Get last message for this chat
		messages, _, _ := s.repo.ListMessages(chat.ID, 1, 1, nil)
		lastMessage := ""
		if len(messages) > 0 {
			lastMessage = messages[len(messages)-1].Content
			if len(lastMessage) > 100 {
				lastMessage = lastMessage[:97] + "..."
			}
		}

		summaries[i] = dto.ChatSessionSummary{
			SessionID:   chat.ID,
			Title:       chat.Title,
			LastMessage: lastMessage,
			UpdatedAt:   chat.UpdatedAt,
		}
	}

	response := dto.ListSessionsResponse(summaries)
	return &response, nil
}

// DeleteChatSession deletes a chat session: DELETE /api/chat/session/{session_id}
func (s *chatService) DeleteChatSession(sessionID uuid.UUID, userID uuid.UUID) error {
	return s.Delete(sessionID, userID)
}

func (s *chatService) UpdateChatSessionTitle(sessionID uuid.UUID, userID uuid.UUID, title string) error {
	chat, err := s.repo.GetByID(sessionID)
	if err != nil {
		return commons.NotFoundError
	}

	isNotOwner := chat.UserID != userID
	if isNotOwner {
		return commons.ForbiddenError
	}

	return s.repo.UpdateTitle(sessionID, title)
}
