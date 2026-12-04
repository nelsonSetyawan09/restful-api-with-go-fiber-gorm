package helpers

import "github.com/gofiber/fiber/v3"

func GetAuthInfo(c fiber.Ctx) (uint, string, bool) {
	userID, ok := c.Locals("user_id").(uint)
	if !ok || userID == 0 {
		return 0, "", false
	}

	role, ok := c.Locals("role").(string)
	if !ok {
		return 0, "", false
	}

	return userID, role, true
}
