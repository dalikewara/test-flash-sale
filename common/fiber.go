package common

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func NewFiberApp() *fiber.App {
	app := fiber.New(fiber.Config{
		Prefork: false,
	})

	return app
}

func FiberSetup(app *fiber.App, healthCheckEndpoint string) {
	app.Use(logger.New())

	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	app.Use(cors.New(cors.Config{}))

	app.Get(healthCheckEndpoint, func(f *fiber.Ctx) error {
		return f.SendStatus(http.StatusOK)
	})
}

func FiberServe(app *fiber.App, port string) error {
	log.Println("fiber runs on port:", port)

	return app.Listen("0.0.0.0:" + port)
}
