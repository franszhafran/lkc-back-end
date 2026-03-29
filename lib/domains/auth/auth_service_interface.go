package auth

import "github.com/franszhafran/lkc-back-end/lib/models"

type AuthServiceInterface interface {
	ValidateToken(token string) (userID string, err error)
	Login(email, password string) (user *models.User, accessToken, refreshToken string, err error)
	RefreshAccessToken(refreshToken string) (newAccessToken string, err error)
	GetUserByID(userID string) (*models.User, error)
}
