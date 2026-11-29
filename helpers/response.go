package helpers

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

type APIResponse struct {
	Message string      `json:"message"`
	Status  int         `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func SendResponse(c fiber.Ctx, response APIResponse) error {
	return c.Status(response.Status).JSON(response)
}

func SendInternalError(c fiber.Ctx, message string, err error) error {
	log.Println(message, err)

	return SendResponse(c, APIResponse{
		Message: "Internal server error",
		Status:  fiber.StatusInternalServerError,
	})
}
