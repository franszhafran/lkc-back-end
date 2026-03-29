package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"github.com/franszhafran/lkc-back-end/lib/models"
)

type RecentDocumentRepository interface {
	Add(userID, documentID uuid.UUID) error
	Remove(userID, documentID uuid.UUID) error
	List(userID uuid.UUID, limit int) ([]models.RecentDocument, error)
}

type recentDocumentRepository struct {
	db *gorm.DB
}

func NewRecentDocumentRepository(db *gorm.DB) RecentDocumentRepository {
	return &recentDocumentRepository{db: db}
}

func (r *recentDocumentRepository) Add(userID, documentID uuid.UUID) error {
	recent := models.RecentDocument{
		UserID:     userID,
		DocumentID: documentID,
		AccessedAt: time.Now(),
	}
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "document_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"accessed_at"}),
	}).Create(&recent).Error
}

func (r *recentDocumentRepository) Remove(userID, documentID uuid.UUID) error {
	return r.db.Where("user_id = ? AND document_id = ?", userID, documentID).Delete(&models.RecentDocument{}).Error
}

func (r *recentDocumentRepository) List(userID uuid.UUID, limit int) ([]models.RecentDocument, error) {
	var recents []models.RecentDocument
	err := r.db.Where("user_id = ?", userID).Order("accessed_at DESC").Limit(limit).Find(&recents).Error
	return recents, err
}
