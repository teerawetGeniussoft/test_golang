package user

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service Servicer
}

func NewHandler(service Servicer) Handler {
	return Handler{service: service}
}

func (h Handler) HandlerGetAllUser(c *fiber.Ctx) error {
	resp := h.service.GetAllUser()
	return c.JSON(resp)
}
