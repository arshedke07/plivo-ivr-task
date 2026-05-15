package handlers

import (
	"log"

	"github.com/arshedke07/plivo-task/plivox"

	"github.com/gofiber/fiber/v2"
)

// sendXML serialises a plivox.Response and writes it as the HTTP response.
func sendXML(c *fiber.Ctx, r plivox.Response) error {
	xml, err := r.Render()
	if err != nil {
		log.Printf("[sendXML] render error: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString("render error")
	}
	c.Set(fiber.HeaderContentType, "application/xml; charset=utf-8")
	return c.SendString(xml)
}
