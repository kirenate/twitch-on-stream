package presentation

import (
	"github.com/gofiber/fiber/v3"
	auth "github.com/gofiber/fiber/v3/middleware/basicauth"
	recover2 "github.com/gofiber/fiber/v3/middleware/recover"
)

func NewApp() *fiber.App {
	app := fiber.New(fiber.Config{Immutable: true})
	app.Use(recover2.New(recover2.Config{EnableStackTrace: true}))
	app.Use(auth.New(auth.Config{Users: map[string]string{
		"olya":  "123",
		"admin": "321",
	}}))

	return app
}
