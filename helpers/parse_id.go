package helpers

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// ParsePublicID membaca dan memvalidasi public ID dari URL.
func ParsePublicID(c fiber.Ctx, param string) (string, error) {
	id := strings.ToUpper(c.Params(param))
	if len(id) != 10 {
		return "", errors.New("invalid ID")
	}

	return id, nil
}
