package handler

import "github.com/gofiber/fiber/v2"

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(Response{
		Code:    status,
		Message: message,
	})
}

func success(c *fiber.Ctx, message string, data interface{}) error {
	return c.JSON(Response{
		Code:    200,
		Message: message,
		Data:    data,
	})
}