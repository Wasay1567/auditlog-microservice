package audit

import (
	"github.com/gofiber/fiber"
)

type handler struct {
	repo Repository
}

func NewHandler(repo Repository) *handler {
	return &handler{repo: repo}
}

func (h *handler) GetLogsByUserID(c *fiber.Ctx) error {
	userID := c.Params("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}

	logs, err := h.repo.GetByUserID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get logs by user ID"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": logs})
}

func (h *handler) GetLogsByAction(c *fiber.Ctx) error {
	action := c.Params("action")
	if action == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "action is required"})
	}

	logs, err := h.repo.GetByAction(c.Context(), action)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get logs by action"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": logs})
}

func (h *handler) GetLogsByTimeRange(c *fiber.Ctx) error {
	start := c.Query("start")
	end := c.Query("end")
	if start == "" || end == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "start and end time are required"})
	}

	logs, err := h.repo.GetByTimeRange(c.Context(), start, end)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get logs by time range"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": logs})
}
