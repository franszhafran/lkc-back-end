package auth

import "github.com/franszhafran/lkc-back-end/lib/models"

type AuthRepositoryInterface interface {
	ValidateToken(token string) (userID string, err error)
	FindUserByEmail(email string) (*models.User, error)
	FindUserByID(userID string) (*models.User, error)
	CreateUser(user *models.User) error
}
