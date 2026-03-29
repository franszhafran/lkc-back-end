package service

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/users/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/users/repository"
	"gorm.io/gorm"
)

type UserService interface {
	GetByID(id uuid.UUID) (*dto.UserResponse, error)
	GetCurrentUser(id uuid.UUID) (*dto.UserResponse, error)
	UpdateCurrentUser(id uuid.UUID, req *dto.UpdateUserRequest) (*dto.UserResponse, error)
	List(query *dto.ListUsersQuery) (*dto.ListUsersResponse, error)
	Delete(id uuid.UUID) error
	CreateOrUpdateFromJWT(id uuid.UUID, email, name, role string, avatarURL *string) (*models.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetByID(id uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return s.toUserResponse(user), nil
}

func (s *userService) GetCurrentUser(id uuid.UUID) (*dto.UserResponse, error) {
	return s.GetByID(id)
}

func (s *userService) UpdateCurrentUser(id uuid.UUID, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	nameProvided := req.Name != ""
	if nameProvided {
		user.Name = req.Name
	}
	avatarProvided := req.AvatarURL != nil
	if avatarProvided {
		user.AvatarURL = req.AvatarURL
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return s.toUserResponse(user), nil
}

func (s *userService) List(query *dto.ListUsersQuery) (*dto.ListUsersResponse, error) {
	page := query.Page
	pageNotProvided := page == 0
	if pageNotProvided {
		page = 1
	}

	limit := query.Limit
	limitNotProvided := limit == 0
	if limitNotProvided {
		limit = 20
	}

	users, total, err := s.repo.List(page, limit, query.Role, query.Search)
	if err != nil {
		return nil, err
	}

	userResponses := make([]dto.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = *s.toUserResponse(&user)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.ListUsersResponse{
		Data: userResponses,
		Pagination: dto.PaginationResponse{
			Page:       page,
			Limit:      limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}

func (s *userService) Delete(id uuid.UUID) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("user not found")
		}
		return err
	}

	return s.repo.Delete(user.ID)
}

func (s *userService) CreateOrUpdateFromJWT(id uuid.UUID, email, name, role string, avatarURL *string) (*models.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			user = &models.User{
				ID:        id,
				Email:     email,
				Name:      name,
				Role:      role,
				AvatarURL: avatarURL,
			}
			if err := s.repo.Create(user); err != nil {
				return nil, err
			}
			return user, nil
		}
		return nil, err
	}

	// Update existing user
	user.Email = email
	user.Name = name
	user.Role = role
	user.AvatarURL = avatarURL

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) toUserResponse(user *models.User) *dto.UserResponse {
	var deletedAt *time.Time
	if user.DeletedAt.Valid {
		t := user.DeletedAt.Time
		deletedAt = &t
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		AvatarURL: user.AvatarURL,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: deletedAt,
	}
}
