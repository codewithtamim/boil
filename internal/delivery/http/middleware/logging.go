package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Logging() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		path := c.Path()
		method := c.Method()
		ip := c.IP()

		err := c.Next()

		duration := time.Since(start)
		status := c.Response().StatusCode()
		log.Printf("[%s] %s %s %d %v", method, path, ip, status, duration)

		return err
	}
}
