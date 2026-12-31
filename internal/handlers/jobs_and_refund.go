package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"venus_backend/internal/middleware"
	"venus_backend/internal/refund"
)

type RefundHandler struct {
	RefundSvc *refund.Service
}

func NewRefundHandler(refundSvc *refund.Service) *RefundHandler {
	return &RefundHandler{
		RefundSvc: refundSvc,
	}
}

// PostRefund handles POST /api/refund
func (h *RefundHandler) PostRefund(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	if uid <= 0 {
		uid = extractUserIDFromHeaders(c)
	}
	if uid <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "المستخدم غير مسجل",
		})
	}

	var req refund.RefundRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "بيانات الطلب غير صالحة: " + err.Error(),
		})
	}

	// Default to calling merchant if not admin overriding
	if req.MerchantID <= 0 {
		req.MerchantID = uid
	}

	// Idempotency key from header if not in body
	if req.IdempotencyKey == "" {
		req.IdempotencyKey = strings.TrimSpace(c.Get("Idempotency-Key"))
	}

	result, err := h.RefundSvc.ProcessRefund(c.Context(), req)
	if err != nil {
		if err == refund.ErrInvalidRefundAmount {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"error": "مبلغ الإرجاع يجب أن يكون أكبر من الصفر",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "فشل تنفيذ عملية الإرجاع المالي: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"refund":  result,
	})
}
