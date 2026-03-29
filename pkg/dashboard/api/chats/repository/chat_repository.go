package repository

import (
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/gorm"
)

type ChatRepository interface {
	Create(chat *models.Chat) error
	GetByID(id uuid.UUID) (*models.Chat, error)
	List(page, limit int, userID *uuid.UUID, search string) ([]models.Chat, int64, error)
	Delete(id uuid.UUID) error
	UpdateTitle(id uuid.UUID, title string) error
	AttachDocuments(chatID uuid.UUID, documentIDs []uuid.UUID) error

	CreateMessage(message *models.ChatMessage) error
	GetMessageByID(id uuid.UUID) (*models.ChatMessage, error)
	ListMessages(chatID uuid.UUID, page, limit int, after *uuid.UUID) ([]models.ChatMessage, int64, error)
}

type chatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

func (r *chatRepository) Create(chat *models.Chat) error {
	return r.db.Create(chat).Error
}

func (r *chatRepository) GetByID(id uuid.UUID) (*models.Chat, error) {
	var chat models.Chat
	if err := r.db.Preload("ChatDocuments").Where("id = ?", id).First(&chat).Error; err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) List(page, limit int, userID *uuid.UUID, search string) ([]models.Chat, int64, error) {
	var chats []models.Chat
	var total int64

	query := r.db.Model(&models.Chat{})

	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}

	searchProvided := search != ""
	if searchProvided {
		searchPattern := "%" + search + "%"
		// Use LOWER() for database-agnostic case-insensitive search
		query = query.Where("LOWER(title) LIKE LOWER(?)", searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&chats).Error; err != nil {
		return nil, 0, err
	}

	return chats, total, nil
}

func (r *chatRepository) Delete(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&models.Chat{}).Error
}

func (r *chatRepository) UpdateTitle(id uuid.UUID, title string) error {
	return r.db.Model(&models.Chat{}).
		Where("id = ?", id).
		Update("title", title).Error
}

func (r *chatRepository) AttachDocuments(chatID uuid.UUID, documentIDs []uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, documentID := range documentIDs {
			chatDocument := &models.ChatDocument{
				ChatID:     chatID,
				DocumentID: documentID,
			}
			if err := tx.Create(chatDocument).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *chatRepository) CreateMessage(message *models.ChatMessage) error {
	return r.db.Create(message).Error
}

func (r *chatRepository) GetMessageByID(id uuid.UUID) (*models.ChatMessage, error) {
	var message models.ChatMessage
	if err := r.db.Where("id = ?", id).First(&message).Error; err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *chatRepository) ListMessages(chatID uuid.UUID, page, limit int, after *uuid.UUID) ([]models.ChatMessage, int64, error) {
	var messages []models.ChatMessage
	var total int64

	query := r.db.Model(&models.ChatMessage{}).Where("chat_id = ?", chatID)

	if after != nil {
		// Get messages after a specific message ID
		var afterMessage models.ChatMessage
		if err := r.db.Where("id = ?", after).First(&afterMessage).Error; err == nil {
			query = query.Where("created_at > ?", afterMessage.CreatedAt)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at ASC").Find(&messages).Error; err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}
