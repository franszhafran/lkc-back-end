package repository

import (
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/gorm"
)

type DocumentRepository interface {
	Create(document *models.Document) error
	GetByID(id uuid.UUID) (*models.Document, error)
	List(page, limit int, createdBy *uuid.UUID, status string, isPublic *bool) ([]models.Document, int64, error)
	Delete(id uuid.UUID) error
	UpdateTitle(id uuid.UUID, title string) error
	UpdatePublicStatus(id uuid.UUID, isPublic bool) error
}

type documentRepository struct {
	db *gorm.DB
}

func NewDocumentRepository(db *gorm.DB) DocumentRepository {
	return &documentRepository{db: db}
}

func (r *documentRepository) Create(document *models.Document) error {
	return r.db.Create(document).Error
}

func (r *documentRepository) GetByID(id uuid.UUID) (*models.Document, error) {
	var document models.Document
	if err := r.db.Where("id = ?", id).First(&document).Error; err != nil {
		return nil, err
	}
	return &document, nil
}

func (r *documentRepository) List(page, limit int, createdBy *uuid.UUID, status string, isPublic *bool) ([]models.Document, int64, error) {
	var documents []models.Document
	var total int64

	query := r.db.Model(&models.Document{})

	// Filter by user's documents OR public documents
	hasCreatedByFilter := createdBy != nil
	if hasCreatedByFilter {
		query = query.Where("created_by = ? OR is_public = ?", createdBy, true)
	}

	statusProvided := status != ""
	if statusProvided {
		query = query.Where("status = ?", status)
	}

	if isPublic != nil {
		query = query.Where("is_public = ?", *isPublic)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&documents).Error; err != nil {
		return nil, 0, err
	}

	return documents, total, nil
}

func (r *documentRepository) Update(document *models.Document) error {
	return r.db.Save(document).Error
}

func (r *documentRepository) UpdateTitle(id uuid.UUID, title string) error {
	return r.db.Model(&models.Document{}).
		Where("id = ?", id).
		Update("filename", title).Error
}

func (r *documentRepository) UpdatePublicStatus(id uuid.UUID, isPublic bool) error {
	return r.db.Model(&models.Document{}).
		Where("id = ?", id).
		Update("is_public", isPublic).Error
}

func (r *documentRepository) Delete(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&models.Document{}).Error
}
