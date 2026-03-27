package pages

import "github.com/gofiber/fiber/v3"

func PagesHandler(c fiber.Ctx) error {
	return c.SendString("Pages")
}
