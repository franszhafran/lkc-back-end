package helpers

import (
	"errors"
	"fmt"
)

type ValidationErrorInterface interface {
	Tag() string
	Param() string
	Field() string
	StructField() string
	Namespace() string
}

// ErrorDetail - placeholder struct
type ErrorDetail struct {
	Field   string
	Message string
}

func ValidationErrorHandler(validationErr ValidationErrorInterface) (detail ErrorDetail, err error) {

	field := validationErr.Field()
	if field == "" {
		err = errors.New("No field found")
		return
	}

	detail.Field = field

	param := validationErr.Param()
	namespace := validationErr.Namespace()
	if namespace != "" {
		field = namespace
	}

	var msg string
	switch validationErr.Tag() {
	case "max":
		msg = fmt.Sprintf("The field %s is exceeding max limit, max=%s", field, param)

	case "min":
		msg = fmt.Sprintf("The field %s is below min limit, min=%s", field, param)

	case "required", "required_if":
		msg = fmt.Sprintf("The field %s is required", field)

	case "oneof":
		msg = fmt.Sprintf("The field %s must be one of %s", field, param)

	case "DateFormatVal":
		msg = fmt.Sprintf("The field %s date format must be 2023-01-01", field)

	case "NumberOrEmail":
		msg = "At least one of mobile number or email must be provided"

	case "NonEmptyArrayVal":
		msg = "The array can't be empty"

	case "enum":
		msg = "Field must be one of described enum value"

	case "symbol":
		msg = "Field symbol must be in correct format"

	case "isNotEmptyString":
		msg = fmt.Sprintf("The field %s must not be empty string", field)

	case "isNotNegativeFloat":
		msg = fmt.Sprintf("The field %s must not be a negative number", field)

	default:
		err = errors.New("Unsupported type of tag")
		return
	}

	detail.Message = msg

	return
}
