package middleware

import "github.com/gofiber/fiber/v2"

// OK writes a unified success envelope: {"ok": true, "data": data}.
func OK(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":   true,
		"data": data,
	})
}

// Created writes a unified 201 envelope: {"ok": true, "data": data}.
func Created(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"ok":   true,
		"data": data,
	})
}

// Fail writes a unified error envelope: {"ok": false, "code": code, "message": message}.
func Fail(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"ok":      false,
		"code":    code,
		"message": message,
	})
}
