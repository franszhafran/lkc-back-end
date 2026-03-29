package middlewares

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/domains/general/dto"
	"github.com/franszhafran/lkc-back-end/lib/helpers"
	"github.com/franszhafran/lkc-back-end/lib/log"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	log.Error(err, err.Error())

	switch err := err.(type) {
	case validator.ValidationErrors:
		// update as needed currenly only return basic error
		var errorDetails []dto.ErrorDetail

		for _, err := range err {
			detail, _ := helpers.ValidationErrorHandler(err)
			errorDetails = append(errorDetails, dto.ErrorDetail{
				Field:   detail.Field,
				Message: detail.Message,
			})
		}

		return c.Status(fiber.StatusBadRequest).JSON(dto.BaseErrorResponse{
			Success: false,
			Status:  400,
			Message: "Validation Error",
			Error: dto.ErrorInfo{
				Code:        400,
				Description: "Validation Error",
			},
			ErrorDetails: errorDetails,
		})

	case commons.ErrorCode:
		return c.Status(err.StatusCode()).JSON(dto.BaseErrorResponse{
			Success: false,
			Status:  err.StatusCode(),
			Message: err.Message(),
			Error: dto.ErrorInfo{
				Code:        int(err),
				Description: err.String(),
			},
		})
	default:
		if strings.HasPrefix(err.Error(), "Cannot ") {
			return c.Status(fiber.StatusNotFound).JSON(dto.BaseErrorResponse{
				Success: false,
				Status:  fiber.StatusNotFound,
				Message: "Not Found",
				Error: dto.ErrorInfo{
					Code:        40400,
					Description: err.Error(),
				},
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(dto.BaseErrorResponse{
			Success: false,
			Status:  fiber.StatusInternalServerError,
			Message: "Internal Server Error",
			Error: dto.ErrorInfo{
				Code:        50000,
				Description: err.Error(),
			},
		})
	}

}
