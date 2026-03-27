package main

import (
	"log"
	"os"
	"project-1/config"
	"project-1/internal/pages"

	"github.com/gofiber/fiber/v3"
)

func main() {
	config.Init()
	port := os.Getenv("PORT")
	app := fiber.New()
	app.Get("/", pages.PagesHandler)
	if err := app.Listen(port); err != nil {
		log.Fatal(err)
	}
}
