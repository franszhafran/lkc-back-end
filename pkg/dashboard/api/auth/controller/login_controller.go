package controller

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/auth/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/config"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/middlewares"
	"gorm.io/gorm"
)

type LoginController struct {
	db *gorm.DB
}

func NewLoginController(db *gorm.DB) *LoginController {
	return &LoginController{db: db}
}

func (ctrl *LoginController) Route(router fiber.Router) {
	// Public endpoints (no auth required)
	router.Post("/login", ctrl.Login)
}

// Login handles temporary development login (no GoAuthentik required)
// @Summary Dev Login - Get JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login request"
// @Success 200 {object} dto.LoginResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /login [post]
func (ctrl *LoginController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate input
	if req.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is required",
		})
	}

	// Get or create user
	var user models.User
	result := ctrl.db.Where("email = ?", req.Email).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		// Create new user if doesn't exist (for dev purposes)
		userID := uuid.New()
		user = models.User{
			ID:    userID,
			Email: req.Email,
			Name:  req.Name,
			Role:  "admin", // Default to admin for development
		}

		if err := ctrl.db.Create(&user).Error; err != nil {
			log.Error(err, "Failed to create user")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to create user",
			})
		}
	} else if result.Error != nil {
		log.Error(result.Error, "Failed to retrieve user")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve user",
		})
	}

	// Generate JWT token
	token, err := ctrl.generateToken(&user)
	if err != nil {
		log.Error(err, "Failed to generate JWT token")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	return c.JSON(dto.LoginResponse{
		Success: true,
		Token:   token,
		User: dto.UserInfo{
			ID:    user.ID.String(),
			Email: user.Email,
			Name:  user.Name,
			Role:  user.Role,
		},
	})
}

// generateToken creates a JWT token for the user
func (ctrl *LoginController) generateToken(user *models.User) (string, error) {
	claims := &middlewares.JWTClaims{
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		AvatarURL: "",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			Issuer:    config.AppConfig.JWTIssuer,
			Audience:  jwt.ClaimStrings{config.AppConfig.JWTAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24 hour token
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.AppConfig.JWTSecretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
