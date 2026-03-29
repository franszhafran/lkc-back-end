package service

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/users/dto"
	"gorm.io/gorm"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) List(page, limit int, role, search string) ([]models.User, int64, error) {
	args := m.Called(page, limit, role, search)
	return args.Get(0).([]models.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Update(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestUserService_GetByID_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	avatarURL := "https://example.com/avatar.png"
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Test User",
		AvatarURL: &avatarURL,
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByID", userID).Return(user, nil)

	response, err := service.GetByID(userID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, user.ID, response.ID)
	assert.Equal(t, user.Email, response.Email)
	assert.Equal(t, user.Name, response.Name)
	assert.Equal(t, user.AvatarURL, response.AvatarURL)
	assert.Equal(t, user.Role, response.Role)

	mockRepo.AssertExpectations(t)
}

func TestUserService_GetByID_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, gorm.ErrRecordNotFound)

	response, err := service.GetByID(userID)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestUserService_GetByID_DatabaseError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, errors.New("database error"))

	response, err := service.GetByID(userID)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, "database error", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestUserService_GetCurrentUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Test User",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByID", userID).Return(user, nil)

	response, err := service.GetCurrentUser(userID)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, user.ID, response.ID)

	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateCurrentUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	avatarURL := "https://example.com/new-avatar.png"
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Old Name",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	req := &dto.UpdateUserRequest{
		Name:      "New Name",
		AvatarURL: &avatarURL,
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Update", mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID && u.Name == "New Name" && u.AvatarURL == &avatarURL
	})).Return(nil)

	response, err := service.UpdateCurrentUser(userID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "New Name", response.Name)
	assert.Equal(t, &avatarURL, response.AvatarURL)

	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateCurrentUser_OnlyName(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	oldAvatar := "https://example.com/old-avatar.png"
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Old Name",
		AvatarURL: &oldAvatar,
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	req := &dto.UpdateUserRequest{
		Name: "New Name",
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Update", mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID && u.Name == "New Name" && u.AvatarURL == &oldAvatar
	})).Return(nil)

	response, err := service.UpdateCurrentUser(userID, req)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "New Name", response.Name)
	assert.Equal(t, &oldAvatar, response.AvatarURL)

	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateCurrentUser_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	req := &dto.UpdateUserRequest{
		Name: "New Name",
	}

	mockRepo.On("GetByID", userID).Return(nil, gorm.ErrRecordNotFound)

	response, err := service.UpdateCurrentUser(userID, req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateCurrentUser_UpdateError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Old Name",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	req := &dto.UpdateUserRequest{
		Name: "New Name",
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Update", mock.Anything).Return(errors.New("update failed"))

	response, err := service.UpdateCurrentUser(userID, req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, "update failed", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestUserService_List_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	users := []models.User{
		{
			ID:        uuid.New(),
			Email:     "user1@example.com",
			Name:      "User One",
			Role:      "user",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Email:     "user2@example.com",
			Name:      "User Two",
			Role:      "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	query := &dto.ListUsersQuery{
		Page:  1,
		Limit: 20,
	}

	mockRepo.On("List", 1, 20, "", "").Return(users, int64(2), nil)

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

func TestUserService_List_DefaultPagination(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	users := []models.User{}
	query := &dto.ListUsersQuery{}

	mockRepo.On("List", 1, 20, "", "").Return(users, int64(0), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 1, response.Pagination.Page)
	assert.Equal(t, 20, response.Pagination.Limit)

	mockRepo.AssertExpectations(t)
}

func TestUserService_List_WithFilters(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	users := []models.User{
		{
			ID:        uuid.New(),
			Email:     "admin@example.com",
			Name:      "Admin User",
			Role:      "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	query := &dto.ListUsersQuery{
		Page:   1,
		Limit:  10,
		Role:   "admin",
		Search: "admin",
	}

	mockRepo.On("List", 1, 10, "admin", "admin").Return(users, int64(1), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Data, 1)
	assert.Equal(t, "admin", response.Data[0].Role)

	mockRepo.AssertExpectations(t)
}

func TestUserService_List_CalculatesTotalPages(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	users := make([]models.User, 25)
	for i := 0; i < 25; i++ {
		users[i] = models.User{
			ID:        uuid.New(),
			Email:     "user@example.com",
			Name:      "User",
			Role:      "user",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	}

	query := &dto.ListUsersQuery{
		Page:  1,
		Limit: 10,
	}

	mockRepo.On("List", 1, 10, "", "").Return(users[:10], int64(25), nil)

	response, err := service.List(query)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, 25, response.Pagination.Total)
	assert.Equal(t, 3, response.Pagination.TotalPages)

	mockRepo.AssertExpectations(t)
}

func TestUserService_Delete_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Test User",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Delete", userID).Return(nil)

	err := service.Delete(userID)
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestUserService_Delete_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, gorm.ErrRecordNotFound)

	err := service.Delete(userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestUserService_Delete_DatabaseError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	user := &models.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Test User",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByID", userID).Return(user, nil)
	mockRepo.On("Delete", userID).Return(errors.New("delete failed"))

	err := service.Delete(userID)
	assert.Error(t, err)
	assert.Equal(t, "delete failed", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestUserService_CreateOrUpdateFromJWT_CreateNewUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	email := "newuser@example.com"
	name := "New User"
	role := "user"
	avatarURL := "https://example.com/avatar.png"

	mockRepo.On("GetByID", userID).Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID && u.Email == email && u.Name == name && u.Role == role && *u.AvatarURL == avatarURL
	})).Return(nil)

	user, err := service.CreateOrUpdateFromJWT(userID, email, name, role, &avatarURL)
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, userID, user.ID)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, name, user.Name)
	assert.Equal(t, role, user.Role)
	assert.Equal(t, &avatarURL, user.AvatarURL)

	mockRepo.AssertExpectations(t)
}

func TestUserService_CreateOrUpdateFromJWT_UpdateExistingUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	existingUser := &models.User{
		ID:        userID,
		Email:     "old@example.com",
		Name:      "Old Name",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	newEmail := "new@example.com"
	newName := "New Name"
	newRole := "admin"
	avatarURL := "https://example.com/new-avatar.png"

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID && u.Email == newEmail && u.Name == newName && u.Role == newRole && *u.AvatarURL == avatarURL
	})).Return(nil)

	user, err := service.CreateOrUpdateFromJWT(userID, newEmail, newName, newRole, &avatarURL)
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, userID, user.ID)
	assert.Equal(t, newEmail, user.Email)
	assert.Equal(t, newName, user.Name)
	assert.Equal(t, newRole, user.Role)
	assert.Equal(t, &avatarURL, user.AvatarURL)

	mockRepo.AssertExpectations(t)
}

func TestUserService_CreateOrUpdateFromJWT_CreateError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	email := "newuser@example.com"
	name := "New User"
	role := "user"

	mockRepo.On("GetByID", userID).Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything).Return(errors.New("create failed"))

	user, err := service.CreateOrUpdateFromJWT(userID, email, name, role, nil)
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "create failed", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestUserService_CreateOrUpdateFromJWT_UpdateError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	existingUser := &models.User{
		ID:        userID,
		Email:     "old@example.com",
		Name:      "Old Name",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mock.Anything).Return(errors.New("update failed"))

	user, err := service.CreateOrUpdateFromJWT(userID, "new@example.com", "New Name", "admin", nil)
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "update failed", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestUserService_CreateOrUpdateFromJWT_DatabaseError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := NewUserService(mockRepo)

	userID := uuid.New()
	mockRepo.On("GetByID", userID).Return(nil, errors.New("database error"))

	user, err := service.CreateOrUpdateFromJWT(userID, "email@example.com", "Name", "user", nil)
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "database error", err.Error())

	mockRepo.AssertExpectations(t)
}
