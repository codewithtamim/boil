package http

import (
	"github.com/codewithtamim/go-clean-arch/internal/delivery/http/handler"
	"github.com/codewithtamim/go-clean-arch/internal/delivery/http/middleware"

	"github.com/gofiber/fiber/v2"
)

func NewRouter(
	userHandler *handler.UserHandler,
	orderHandler *handler.OrderHandler,
) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		},
	})

	app.Use(middleware.Recovery())
	app.Use(middleware.Logging())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	v1 := app.Group("/api/v1")

	users := v1.Group("/users")
	users.Get("/", userHandler.GetAll)
	users.Get("/:id", userHandler.GetByID)
	users.Post("/", userHandler.Create)
	users.Put("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)

	orders := v1.Group("/orders")
	orders.Get("/", orderHandler.GetAll)
	orders.Get("/user/:user_id", orderHandler.GetByUserID)
	orders.Get("/:id", orderHandler.GetByID)
	orders.Post("/", orderHandler.Create)
	orders.Put("/:id", orderHandler.Update)
	orders.Delete("/:id", orderHandler.Delete)

	return app
}
