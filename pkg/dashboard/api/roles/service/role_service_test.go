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
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/dto"
	"gorm.io/gorm"
)

// MockRoleRepository is a mock implementation of RoleRepository
type MockRoleRepository struct {
	mock.Mock
}

func (m *MockRoleRepository) Create(role *models.Role) error {
	args := m.Called(role)
	return args.Error(0)
}

func (m *MockRoleRepository) GetByID(id uuid.UUID) (*models.Role, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Role), args.Error(1)
}

func (m *MockRoleRepository) List(page, limit int) ([]models.Role, int64, error) {
	args := m.Called(page, limit)
	return args.Get(0).([]models.Role), args.Get(1).(int64), args.Error(2)
}

func (m *MockRoleRepository) Update(role *models.Role) error {
	args := m.Called(role)
	return args.Error(0)
}

func (m *MockRoleRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockRoleRepository) AssignPermissions(roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	args := m.Called(roleID, permissionIDs)
	return args.Error(0)
}

func (m *MockRoleRepository) GetPermissions(roleID uuid.UUID) ([]models.Permission, error) {
	args := m.Called(roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Permission), args.Error(1)
}

func TestRoleService_Create_Success(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	req := &dto.CreateRoleRequest{
		Name:        "Editor",
		Description: "Can edit documents",
	}

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        req.Name,
		Description: req.Description,
		CreatedAt:   time.Now(),
	}

	mockRepo.On("Create", mock.MatchedBy(func(r *models.Role) bool {
		return r.Name == req.Name && r.Description == req.Description
	})).Run(func(args mock.Arguments) {
		r := args.Get(0).(*models.Role)
		r.ID = roleID
		r.CreatedAt = time.Now()
	}).Return(nil)

	mockRepo.On("GetByID", mock.Anything).Return(role, nil)
	mockRepo.On("GetPermissions", mock.Anything).Return([]models.Permission{}, nil)

	response, err := service.Create(req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, req.Name, response.Name)
	assert.Equal(t, req.Description, response.Description)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Create_WithPermissions(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	permissionID1 := uuid.New()
	permissionID2 := uuid.New()
	req := &dto.CreateRoleRequest{
		Name:          "Editor",
		Description:   "Can edit documents",
		PermissionIDs: []uuid.UUID{permissionID1, permissionID2},
	}

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        req.Name,
		Description: req.Description,
		CreatedAt:   time.Now(),
	}

	permissions := []models.Permission{
		{
			ID:          permissionID1,
			Name:        "edit_documents",
			Description: "Can edit documents",
			Category:    "documents",
		},
		{
			ID:          permissionID2,
			Name:        "delete_documents",
			Description: "Can delete documents",
			Category:    "documents",
		},
	}

	mockRepo.On("Create", mock.Anything).Run(func(args mock.Arguments) {
		r := args.Get(0).(*models.Role)
		r.ID = roleID
		r.CreatedAt = time.Now()
	}).Return(nil)

	mockRepo.On("AssignPermissions", mock.Anything, req.PermissionIDs).Return(nil)
	mockRepo.On("GetByID", mock.Anything).Return(role, nil)
	mockRepo.On("GetPermissions", mock.Anything).Return(permissions, nil)

	response, err := service.Create(req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, req.Name, response.Name)
	assert.Len(t, response.Permissions, 2)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Create_AssignPermissionsFails(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	permissionID := uuid.New()
	req := &dto.CreateRoleRequest{
		Name:          "Editor",
		Description:   "Can edit documents",
		PermissionIDs: []uuid.UUID{permissionID},
	}

	mockRepo.On("Create", mock.Anything).Run(func(args mock.Arguments) {
		r := args.Get(0).(*models.Role)
		r.ID = uuid.New()
		r.CreatedAt = time.Now()
	}).Return(nil)

	mockRepo.On("AssignPermissions", mock.Anything, req.PermissionIDs).Return(errors.New("permission assignment failed"))

	response, err := service.Create(req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, "permission assignment failed", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestRoleService_GetByID_Success(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Admin",
		Description: "Administrator role",
		CreatedAt:   time.Now(),
	}

	permissions := []models.Permission{
		{
			ID:          uuid.New(),
			Name:        "manage_users",
			Description: "Can manage users",
			Category:    "users",
		},
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("GetPermissions", roleID).Return(permissions, nil)

	response, err := service.GetByID(roleID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, role.ID, response.ID)
	assert.Equal(t, role.Name, response.Name)
	assert.Len(t, response.Permissions, 1)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_GetByID_NotFound(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	mockRepo.On("GetByID", roleID).Return(nil, gorm.ErrRecordNotFound)

	response, err := service.GetByID(roleID)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, commons.NotFoundError, err)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_GetByID_PermissionsError(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Admin",
		Description: "Administrator role",
		CreatedAt:   time.Now(),
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("GetPermissions", roleID).Return(nil, errors.New("permission fetch failed"))

	response, err := service.GetByID(roleID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Permissions, 0) // Returns empty slice on error

	mockRepo.AssertExpectations(t)
}

func TestRoleService_List_Success(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roles := []models.Role{
		{
			ID:          uuid.New(),
			Name:        "Admin",
			Description: "Administrator",
			CreatedAt:   time.Now(),
		},
		{
			ID:          uuid.New(),
			Name:        "Editor",
			Description: "Editor role",
			CreatedAt:   time.Now(),
		},
	}

	query := &dto.ListRolesQuery{
		Page:  1,
		Limit: 20,
	}

	mockRepo.On("List", 1, 20).Return(roles, int64(2), nil)
	mockRepo.On("GetPermissions", mock.Anything).Return([]models.Permission{}, nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 20, response.Pagination.Limit)
	assert.Equal(t, 2, response.Pagination.Total)
	assert.Equal(t, 1, response.Pagination.TotalPages)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_List_DefaultPagination(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roles := []models.Role{}
	query := &dto.ListRolesQuery{}

	mockRepo.On("List", 1, 20).Return(roles, int64(0), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 20, response.Pagination.Limit)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_List_CalculatesTotalPages(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roles := make([]models.Role, 10)
	for i := 0; i < 10; i++ {
		roles[i] = models.Role{
			ID:          uuid.New(),
			Name:        "Role",
			Description: "Description",
			CreatedAt:   time.Now(),
		}
	}

	query := &dto.ListRolesQuery{
		Page:  1,
		Limit: 10,
	}

	mockRepo.On("List", 1, 10).Return(roles, int64(25), nil)
	mockRepo.On("GetPermissions", mock.Anything).Return([]models.Permission{}, nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 25, response.Pagination.Total)
	assert.Equal(t, 3, response.Pagination.TotalPages)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Update_Success(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Old Name",
		Description: "Old Description",
		CreatedAt:   time.Now(),
	}

	req := &dto.UpdateRoleRequest{
		Name:        "New Name",
		Description: "New Description",
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("Update", mock.MatchedBy(func(r *models.Role) bool {
		return r.ID == roleID && r.Name == "New Name" && r.Description == "New Description"
	})).Return(nil)
	mockRepo.On("GetPermissions", roleID).Return([]models.Permission{}, nil)

	response, err := service.Update(roleID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "New Name", response.Name)
	assert.Equal(t, "New Description", response.Description)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Update_OnlyDescription(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Admin",
		Description: "Old Description",
		CreatedAt:   time.Now(),
	}

	req := &dto.UpdateRoleRequest{
		Description: "New Description",
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("Update", mock.MatchedBy(func(r *models.Role) bool {
		return r.ID == roleID && r.Name == "Admin" && r.Description == "New Description"
	})).Return(nil)
	mockRepo.On("GetPermissions", roleID).Return([]models.Permission{}, nil)

	response, err := service.Update(roleID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "Admin", response.Name)
	assert.Equal(t, "New Description", response.Description)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Update_NotFound(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	req := &dto.UpdateRoleRequest{
		Name: "New Name",
	}

	mockRepo.On("GetByID", roleID).Return(nil, gorm.ErrRecordNotFound)

	response, err := service.Update(roleID, req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, commons.NotFoundError, err)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Update_WithPermissions(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Editor",
		Description: "Editor role",
		CreatedAt:   time.Now(),
	}

	permissionID := uuid.New()
	req := &dto.UpdateRoleRequest{
		Name:          "New Editor",
		Description:   "Updated editor role",
		PermissionIDs: []uuid.UUID{permissionID},
	}

	permissions := []models.Permission{
		{
			ID:          permissionID,
			Name:        "edit_documents",
			Description: "Can edit documents",
			Category:    "documents",
		},
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)
	mockRepo.On("AssignPermissions", roleID, req.PermissionIDs).Return(nil)
	mockRepo.On("GetPermissions", roleID).Return(permissions, nil)

	response, err := service.Update(roleID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Permissions, 1)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Delete_Success(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Editor",
		Description: "Editor role",
		CreatedAt:   time.Now(),
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("Delete", roleID).Return(nil)

	err := service.Delete(roleID)
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_Delete_NotFound(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	mockRepo.On("GetByID", roleID).Return(nil, gorm.ErrRecordNotFound)

	err := service.Delete(roleID)
	assert.Error(t, err)
	assert.Equal(t, commons.NotFoundError, err)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_AssignPermissions_Success(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Editor",
		Description: "Editor role",
		CreatedAt:   time.Now(),
	}

	permissionID1 := uuid.New()
	permissionID2 := uuid.New()
	req := &dto.AssignPermissionsRequest{
		PermissionIDs: []uuid.UUID{permissionID1, permissionID2},
	}

	permissions := []models.Permission{
		{
			ID:          permissionID1,
			Name:        "edit_documents",
			Description: "Can edit documents",
			Category:    "documents",
		},
		{
			ID:          permissionID2,
			Name:        "delete_documents",
			Description: "Can delete documents",
			Category:    "documents",
		},
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("AssignPermissions", roleID, req.PermissionIDs).Return(nil)
	mockRepo.On("GetPermissions", roleID).Return(permissions, nil)

	response, err := service.AssignPermissions(roleID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Permissions, 2)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_AssignPermissions_NotFound(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	req := &dto.AssignPermissionsRequest{
		PermissionIDs: []uuid.UUID{uuid.New()},
	}

	mockRepo.On("GetByID", roleID).Return(nil, gorm.ErrRecordNotFound)

	response, err := service.AssignPermissions(roleID, req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, commons.NotFoundError, err)

	mockRepo.AssertExpectations(t)
}

func TestRoleService_AssignPermissions_AssignError(t *testing.T) {
	mockRepo := new(MockRoleRepository)
	service := NewRoleService(mockRepo)

	roleID := uuid.New()
	role := &models.Role{
		ID:          roleID,
		Name:        "Editor",
		Description: "Editor role",
		CreatedAt:   time.Now(),
	}

	req := &dto.AssignPermissionsRequest{
		PermissionIDs: []uuid.UUID{uuid.New()},
	}

	mockRepo.On("GetByID", roleID).Return(role, nil)
	mockRepo.On("AssignPermissions", roleID, req.PermissionIDs).Return(errors.New("assign failed"))

	response, err := service.AssignPermissions(roleID, req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, "assign failed", err.Error())

	mockRepo.AssertExpectations(t)
}
