package service

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/dto"
)

// MockPermissionRepository is a mock implementation of PermissionRepository
type MockPermissionRepository struct {
	mock.Mock
}

func (m *MockPermissionRepository) List(page, limit int, category string) ([]models.Permission, int64, error) {
	args := m.Called(page, limit, category)
	return args.Get(0).([]models.Permission), args.Get(1).(int64), args.Error(2)
}

func TestPermissionService_List_Success(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	permissions := []models.Permission{
		{
			ID:          uuid.New(),
			Name:        "create_documents",
			Description: "Can create documents",
			Category:    "documents",
		},
		{
			ID:          uuid.New(),
			Name:        "edit_documents",
			Description: "Can edit documents",
			Category:    "documents",
		},
		{
			ID:          uuid.New(),
			Name:        "manage_users",
			Description: "Can manage users",
			Category:    "users",
		},
	}

	query := &dto.ListPermissionsQuery{
		Page:  1,
		Limit: 50,
	}

	mockRepo.On("List", 1, 50, "").Return(permissions, int64(3), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 3)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 50, response.Pagination.Limit)
	assert.Equal(t, 3, response.Pagination.Total)
	assert.Equal(t, 1, response.Pagination.TotalPages)

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_List_DefaultPagination(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	permissions := []models.Permission{}
	query := &dto.ListPermissionsQuery{}

	mockRepo.On("List", 1, 50, "").Return(permissions, int64(0), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 50, response.Pagination.Limit)
	assert.Equal(t, 0, response.Pagination.Total)

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_List_WithCategoryFilter(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	permissions := []models.Permission{
		{
			ID:          uuid.New(),
			Name:        "create_documents",
			Description: "Can create documents",
			Category:    "documents",
		},
		{
			ID:          uuid.New(),
			Name:        "edit_documents",
			Description: "Can edit documents",
			Category:    "documents",
		},
	}

	query := &dto.ListPermissionsQuery{
		Page:     1,
		Limit:    50,
		Category: "documents",
	}

	mockRepo.On("List", 1, 50, "documents").Return(permissions, int64(2), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, "documents", response.Data[0].Category)
	assert.Equal(t, "documents", response.Data[1].Category)

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_List_CalculatesTotalPages(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	permissions := make([]models.Permission, 20)
	for i := 0; i < 20; i++ {
		permissions[i] = models.Permission{
			ID:          uuid.New(),
			Name:        "permission",
			Description: "Permission description",
			Category:    "category",
		}
	}

	query := &dto.ListPermissionsQuery{
		Page:  1,
		Limit: 20,
	}

	mockRepo.On("List", 1, 20, "").Return(permissions, int64(55), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 55, response.Pagination.Total)
	assert.Equal(t, 3, response.Pagination.TotalPages) // 55/20 = 2.75 -> 3 pages

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_List_ExactPages(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	permissions := make([]models.Permission, 20)
	for i := 0; i < 20; i++ {
		permissions[i] = models.Permission{
			ID:          uuid.New(),
			Name:        "permission",
			Description: "Permission description",
			Category:    "category",
		}
	}

	query := &dto.ListPermissionsQuery{
		Page:  1,
		Limit: 20,
	}

	mockRepo.On("List", 1, 20, "").Return(permissions, int64(60), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 60, response.Pagination.Total)
	assert.Equal(t, 3, response.Pagination.TotalPages) // 60/20 = 3 pages exactly

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_List_DatabaseError(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	query := &dto.ListPermissionsQuery{
		Page:  1,
		Limit: 50,
	}

	mockRepo.On("List", 1, 50, "").Return([]models.Permission{}, int64(0), errors.New("database error"))

	response, err := service.List(query)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, "database error", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_List_MultipleCategories(t *testing.T) {
	mockRepo := new(MockPermissionRepository)
	service := NewPermissionService(mockRepo)

	permissions := []models.Permission{
		{
			ID:          uuid.New(),
			Name:        "manage_users",
			Description: "Can manage users",
			Category:    "users",
		},
	}

	query := &dto.ListPermissionsQuery{
		Page:     2,
		Limit:    10,
		Category: "users",
	}

	mockRepo.On("List", 2, 10, "users").Return(permissions, int64(1), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 1)
	assert.Equal(t, 2, response.Pagination.Page)

	mockRepo.AssertExpectations(t)
}

func TestPermissionService_toResponse(t *testing.T) {
	service := &permissionService{}

	permission := &models.Permission{
		ID:          uuid.New(),
		Name:        "test_permission",
		Description: "Test permission description",
		Category:    "test",
	}

	response := service.toResponse(permission)

	assert.NotNil(t, response)
	assert.Equal(t, permission.ID, response.ID)
	assert.Equal(t, permission.Name, response.Name)
	assert.Equal(t, permission.Description, response.Description)
	assert.Equal(t, permission.Category, response.Category)
}
