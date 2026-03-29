package service

import (
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/repository"
)

type PermissionService interface {
	List(query *dto.ListPermissionsQuery) (*dto.ListPermissionsResponse, error)
}

type permissionService struct {
	repo repository.PermissionRepository
}

func NewPermissionService(repo repository.PermissionRepository) PermissionService {
	return &permissionService{repo: repo}
}

func (s *permissionService) List(query *dto.ListPermissionsQuery) (*dto.ListPermissionsResponse, error) {
	shouldDefaultPage := query.Page == 0
	if shouldDefaultPage {
		query.Page = 1
	}

	shouldDefaultLimit := query.Limit == 0
	if shouldDefaultLimit {
		query.Limit = 50
	}

	permissions, total, err := s.repo.List(query.Page, query.Limit, query.Category)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.PermissionResponse, len(permissions))
	for i, perm := range permissions {
		responses[i] = *s.toResponse(&perm)
	}

	totalPages := int(total) / query.Limit
	hasRemainder := int(total)%query.Limit != 0
	if hasRemainder {
		totalPages++
	}

	return &dto.ListPermissionsResponse{
		Data: responses,
		Pagination: dto.PaginationResponse{
			Page:       query.Page,
			Limit:      query.Limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}

func (s *permissionService) toResponse(permission *models.Permission) *dto.PermissionResponse {
	return &dto.PermissionResponse{
		ID:          permission.ID,
		Name:        permission.Name,
		Description: permission.Description,
		Category:    permission.Category,
	}
}
