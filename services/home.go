package services

import "github.com/gofiber/fiber/v2"

func Welcome(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"mesaj": "Merhaba! Ana sayfadasınız :)",
	})
}
