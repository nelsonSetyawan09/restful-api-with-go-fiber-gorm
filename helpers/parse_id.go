package helpers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func ParseID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil || id == 0 {
		return 0, errors.New("invalid ID")
	}

	return uint(id), nil
}
