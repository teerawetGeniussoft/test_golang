package main

import (
	"log"
	"test_golang/user"

	"github.com/gofiber/fiber/v2"
)

func main() {

	service := user.NewService()
	handler := user.NewHandler(service)

	app := fiber.New()
	app.Get("/getAllUser", func(c *fiber.Ctx) error {
		return handler.HandlerGetAllUser(c)
	})

	log.Fatal(app.Listen(":3000"))

}
