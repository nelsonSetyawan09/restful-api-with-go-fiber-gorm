package helpers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func ParseParamID(c fiber.Ctx, param string) (uint, error) {
	id, err := strconv.ParseUint(c.Params(param), 10, 32)
	if err != nil || id == 0 {
		return 0, errors.New("invalid ID")
	}

	return uint(id), nil
}

func ParseID(c fiber.Ctx) (uint, error) {
	return ParseParamID(c, "id")
}
