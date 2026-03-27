package main

import (
	"project-1/config"

	"github.com/gofiber/fiber/v3"
)

func main() {
	config.Init()
	app := fiber.New()

	app.Listen(":3000")
}
