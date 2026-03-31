package routers

import (
	"stability-test-task-api/handlers"

	"github.com/gofiber/fiber/v2"
)

func RouterApp(c *fiber.App) {
	c.Get("/tasks", handlers.GetTasks)
	c.Get("/tasks/:id", handlers.GetTask)
	c.Post("/tasks", handlers.CreateTask)
	c.Delete("tasks/:id", handlers.DeleteTask)

}
