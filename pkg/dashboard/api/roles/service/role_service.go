package service

import (
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/repository"
)

type RoleService interface {
	Create(req *dto.CreateRoleRequest) (*dto.RoleResponse, error)
	GetByID(id uuid.UUID) (*dto.RoleResponse, error)
	List(query *dto.ListRolesQuery) (*dto.ListRolesResponse, error)
	Update(id uuid.UUID, req *dto.UpdateRoleRequest) (*dto.RoleResponse, error)
	Delete(id uuid.UUID) error
	AssignPermissions(id uuid.UUID, req *dto.AssignPermissionsRequest) (*dto.RoleResponse, error)
}

type roleService struct {
	repo repository.RoleRepository
}

func NewRoleService(repo repository.RoleRepository) RoleService {
	return &roleService{repo: repo}
}

func (s *roleService) Create(req *dto.CreateRoleRequest) (*dto.RoleResponse, error) {
	role := &models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.repo.Create(role); err != nil {
		return nil, err
	}

	// Assign permissions if provided
	hasPermissionIDs := len(req.PermissionIDs) > 0
	if hasPermissionIDs {
		if err := s.repo.AssignPermissions(role.ID, req.PermissionIDs); err != nil {
			return nil, err
		}
	}

	return s.GetByID(role.ID)
}

func (s *roleService) GetByID(id uuid.UUID) (*dto.RoleResponse, error) {
	role, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	permissions, err := s.repo.GetPermissions(id)
	if err != nil {
		permissions = []models.Permission{}
	}

	return s.toResponse(role, permissions), nil
}

func (s *roleService) List(query *dto.ListRolesQuery) (*dto.ListRolesResponse, error) {
	shouldDefaultPage := query.Page == 0
	if shouldDefaultPage {
		query.Page = 1
	}

	shouldDefaultLimit := query.Limit == 0
	if shouldDefaultLimit {
		query.Limit = 20
	}

	roles, total, err := s.repo.List(query.Page, query.Limit)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.RoleResponse, len(roles))
	for i, role := range roles {
		permissions, _ := s.repo.GetPermissions(role.ID)
		if permissions == nil {
			permissions = []models.Permission{}
		}
		responses[i] = *s.toResponse(&role, permissions)
	}

	totalPages := int(total) / query.Limit
	hasRemainder := int(total)%query.Limit != 0
	if hasRemainder {
		totalPages++
	}

	return &dto.ListRolesResponse{
		Data: responses,
		Pagination: dto.PaginationResponse{
			Page:       query.Page,
			Limit:      query.Limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}

func (s *roleService) Update(id uuid.UUID, req *dto.UpdateRoleRequest) (*dto.RoleResponse, error) {
	role, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	hasNameUpdate := req.Name != ""
	if hasNameUpdate {
		role.Name = req.Name
	}

	role.Description = req.Description

	if err := s.repo.Update(role); err != nil {
		return nil, err
	}

	// Update permissions if provided
	hasPermissionIDs := len(req.PermissionIDs) > 0
	if hasPermissionIDs {
		if err := s.repo.AssignPermissions(role.ID, req.PermissionIDs); err != nil {
			return nil, err
		}
	}

	return s.GetByID(id)
}

func (s *roleService) Delete(id uuid.UUID) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return commons.NotFoundError
	}

	return s.repo.Delete(id)
}

func (s *roleService) AssignPermissions(id uuid.UUID, req *dto.AssignPermissionsRequest) (*dto.RoleResponse, error) {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	if err := s.repo.AssignPermissions(id, req.PermissionIDs); err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *roleService) toResponse(role *models.Role, permissions []models.Permission) *dto.RoleResponse {
	permResponses := make([]dto.PermissionResponse, len(permissions))
	for i, perm := range permissions {
		permResponses[i] = dto.PermissionResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			Description: perm.Description,
			Category:    perm.Category,
		}
	}

	return &dto.RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: permResponses,
		CreatedAt:   role.CreatedAt,
	}
}
