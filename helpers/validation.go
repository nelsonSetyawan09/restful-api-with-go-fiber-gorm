package helpers

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New()

	// Use JSON field name instead of Go struct field name
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]

		if name == "-" {
			return ""
		}

		if name == "" {
			return field.Name
		}

		return name
	})

	// Reject strings containing only whitespace
	_ = v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	})

	return v
}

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
		name := field.Field()

		switch field.Tag() {

		case "required":
			messages[name] = fmt.Sprintf("%s is required", name)

		case "notblank":
			messages[name] = fmt.Sprintf("%s cannot contain only whitespace", name)

		case "email":
			messages[name] = "Invalid email format"

		case "min":
			messages[name] = getMinMessage(name, field)

		case "max":
			messages[name] = getMaxMessage(name, field)

		case "gt":
			messages[name] = fmt.Sprintf("%s must be greater than %s", name, field.Param())

		case "gte":
			messages[name] = fmt.Sprintf("%s must be greater than or equal to %s", name, field.Param())

		case "lt":
			messages[name] = fmt.Sprintf("%s must be less than %s", name, field.Param())

		case "lte":
			messages[name] = fmt.Sprintf("%s must be less than or equal to %s", name, field.Param())

		case "url":
			messages[name] = fmt.Sprintf("%s must be a valid URL", name)

		case "oneof":
			messages[name] = fmt.Sprintf("%s must be one of: %s", name, field.Param())

		case "len":
			messages[name] = fmt.Sprintf("%s has an invalid length", name)

		default:
			messages[name] = fmt.Sprintf("Invalid %s", name)
		}
	}

	return messages
}

// Get minimum validation message based on field type
func getMinMessage(name string, field validator.FieldError) string {
	switch field.Kind() {

	case reflect.String:
		return fmt.Sprintf("%s must be at least %s characters", name, field.Param())

	case reflect.Slice, reflect.Array, reflect.Map:
		return fmt.Sprintf("%s must contain at least %s items", name, field.Param())

	default:
		return fmt.Sprintf("%s must be at least %s", name, field.Param())
	}
}

// Get maximum validation message based on field type
func getMaxMessage(name string, field validator.FieldError) string {
	switch field.Kind() {

	case reflect.String:
		return fmt.Sprintf("%s must not exceed %s characters", name, field.Param())

	case reflect.Slice, reflect.Array, reflect.Map:
		return fmt.Sprintf("%s must not contain more than %s items", name, field.Param())

	default:
		return fmt.Sprintf("%s must not exceed %s", name, field.Param())
	}
}
