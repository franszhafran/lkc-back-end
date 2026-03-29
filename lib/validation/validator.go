package validations

import (
	"math"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var Validator = func(v interface{}, c *fiber.Ctx) error {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]

		if name == "-" {
			return ""
		}

		return name
	})

	validate.RegisterValidation("enum", EnumValidator)
	validate.RegisterValidation("symbol", SymbolValidator)
	validate.RegisterValidation("isNotEmptyString", IsNotEmptyStringValidator)
	validate.RegisterValidation("isNotNegativeFloat", IsNotNegativeFloatValidator)

	return validate.Struct(v)
}

func EnumValidator(fl validator.FieldLevel) bool {
	if enum, ok := fl.Field().Interface().(interface{ IsValid() bool }); ok {
		return enum.IsValid()
	}
	return false
}

func SymbolValidator(fl validator.FieldLevel) bool {
	str, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	parts := strings.Split(str, "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return false
	}

	return true
}

func IsNotEmptyStringValidator(fl validator.FieldLevel) bool {
	str, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	if str == "" {
		return false
	}

	return true
}

func IsNotNegativeFloatValidator(fl validator.FieldLevel) bool {
	value := fl.Field().Float()
	return !math.Signbit(value)
}
