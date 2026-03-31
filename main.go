package main

import (
	"stability-test-task-api/routers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	routers.RouterApp(app)

	app.Listen(":3000")
}
