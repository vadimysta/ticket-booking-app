package handlers

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vadimysta/ticket-booking-app/internal/lib/api/response"
	"github.com/vadimysta/ticket-booking-app/internal/lib/logger/sl"
	"github.com/vadimysta/ticket-booking-app/internal/model"
)

type EventHandlers struct {
	repo   model.EventRepository
	logger *slog.Logger
}

func NewEventHandler(event model.EventRepository, logger *slog.Logger) *EventHandlers {
	return &EventHandlers{repo: event, logger: logger}
}

func (h *EventHandlers) GetMany(c *fiber.Ctx) error {

	context, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))

	defer cancel()

	events, err := h.repo.GetMany(context)
	if err != nil {

		h.logger.Error("failed to get events", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("failed to get events"),
		)

	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"data":   events,
	})

}

func (h *EventHandlers) GetOne(c *fiber.Ctx) error {

	context, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))

	defer cancel()

	id, err := c.ParamsInt("id")
	if err != nil {

		h.logger.Error("invalid event ID", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("invalid event ID"),
		)

	}

	eventOne, err := h.repo.GetOne(context, uint(id))
	if err != nil {

		h.logger.Error("failed to get event from DB", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("failed to get event from DB"),
		)

	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"data":   eventOne,
	})

}

func (h *EventHandlers) CreateOne(c *fiber.Ctx) error {

	context, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))

	defer cancel()

	event := &model.Event{}

	if err := c.BodyParser(event); err != nil {

		h.logger.Error("failed to parse request body", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("failed to parse request body"),
		)

	}

	createdEvent, err := h.repo.CreateOne(context, event)
	if err != nil {

		h.logger.Error("failed to create event", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("failed to create event"),
		)

	}

	h.logger.Info("event created successfully")

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"data":   createdEvent,
	})

}

func (h *EventHandlers) UpdateOne(c *fiber.Ctx) error {

	context, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))

	defer cancel()

	id, err := c.ParamsInt("id")
	if err != nil {

		h.logger.Error("invalid event ID", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("invalid event ID"),
		)

	}

	updateData := make(map[string]interface{})
	if err := c.BodyParser(&updateData); err != nil {

		h.logger.Error("failed to parse JSON", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to parse JSON"))

	}

	updateEvent, err := h.repo.UpdateOne(context, uint(id), updateData)
	if err != nil {

		h.logger.Error("failed to update event", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("failed to update event"),
		)

	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"data":   updateEvent,
	})

}

func (h *EventHandlers) DeleteOne(c *fiber.Ctx) error {

	context, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))

	defer cancel()

	id, err := c.ParamsInt("id")
	if err != nil {

		h.logger.Error("invalid event ID", "error", sl.Err(err))

		return c.Status(fiber.StatusOK).JSON(
			response.Error("invalid event ID"),
		)

	}

	if err := h.repo.DeleteOne(context, uint(id)); err != nil {
		h.logger.Error("event not found", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(
			response.Error("event not found"),
		)

	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"data":   "deleted",
	})

}
