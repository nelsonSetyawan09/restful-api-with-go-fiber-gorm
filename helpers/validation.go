package helpers

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateRequest(data interface{}) map[string]string {
	err := validate.Struct(data)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return map[string]string{
			"error": err.Error(),
		}
	}

	messages := make(map[string]string)

	for _, field := range validationErrors {
		switch field.Tag() {
		case "required":
			messages[field.Field()] = field.Field() + " is required"
		case "email":
			messages[field.Field()] = "Invalid email format"
		case "min":
			messages[field.Field()] = field.Field() + " is too short"
		case "max":
			messages[field.Field()] = field.Field() + " is too long"
		default:
			messages[field.Field()] = "Invalid " + field.Field()

		}
	}

	return messages
}
