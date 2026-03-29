package repository

import (
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/gorm"
)

type LLMTaskRepository interface {
	Create(task *models.LLMChatTask) error
	GetByID(id uuid.UUID) (*models.LLMChatTask, error)
	UpdateStatus(id uuid.UUID, status string) error
	UpdateResult(id uuid.UUID, result *models.LLMTaskResult) error
	UpdateError(id uuid.UUID, errMsg string) error
	UpdateAssistantSaved(id uuid.UUID) error
	GetPendingTasks(limit int) ([]models.LLMChatTask, error)
}

type llmTaskRepository struct {
	db *gorm.DB
}

func NewLLMTaskRepository(db *gorm.DB) LLMTaskRepository {
	return &llmTaskRepository{db: db}
}

func (r *llmTaskRepository) Create(task *models.LLMChatTask) error {
	return r.db.Create(task).Error
}

func (r *llmTaskRepository) GetByID(id uuid.UUID) (*models.LLMChatTask, error) {
	var task models.LLMChatTask
	if err := r.db.Where("id = ?", id).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *llmTaskRepository) UpdateStatus(id uuid.UUID, status string) error {
	return r.db.Model(&models.LLMChatTask{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *llmTaskRepository) UpdateResult(id uuid.UUID, result *models.LLMTaskResult) error {
	now := gorm.Expr("NOW()")
	return r.db.Model(&models.LLMChatTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       "completed",
			"result":       result,
			"completed_at": now,
		}).Error
}

func (r *llmTaskRepository) UpdateError(id uuid.UUID, errMsg string) error {
	now := gorm.Expr("NOW()")
	return r.db.Model(&models.LLMChatTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       "error",
			"error":        errMsg,
			"completed_at": now,
		}).Error
}

func (r *llmTaskRepository) UpdateAssistantSaved(id uuid.UUID) error {
	return r.db.Model(&models.LLMChatTask{}).
		Where("id = ?", id).
		Update("assistant_saved", true).Error
}

func (r *llmTaskRepository) GetPendingTasks(limit int) ([]models.LLMChatTask, error) {
	var tasks []models.LLMChatTask
	err := r.db.
		Where("status = ?", "pending").
		Order("created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}
