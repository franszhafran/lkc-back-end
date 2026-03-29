package repository

import (
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/gorm"
)

type PermissionRepository interface {
	List(page, limit int, category string) ([]models.Permission, int64, error)
}

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) List(page, limit int, category string) ([]models.Permission, int64, error) {
	var permissions []models.Permission
	var total int64

	query := r.db.Model(&models.Permission{})

	hasCategoryFilter := category != ""
	if hasCategoryFilter {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("category, name").Find(&permissions).Error; err != nil {
		return nil, 0, err
	}

	return permissions, total, nil
}
