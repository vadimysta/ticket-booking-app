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

type TicketHandlers struct {
    repo   model.TicketRepository
    logger *slog.Logger
}

func NewTicketHandler(repo model.TicketRepository, logger *slog.Logger) *TicketHandlers {
    return &TicketHandlers{repo: repo, logger: logger}
}

func (h *TicketHandlers) GetMany(c *fiber.Ctx) error {

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    
    defer cancel()

    tickets, err := h.repo.GetMany(ctx)
    if err != nil {
        h.logger.Error("failed to get tickets", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to get tickets"))
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": response.OK(),
        "data":   tickets,
    })

}

func (h *TicketHandlers) GetOne(c *fiber.Ctx) error {

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

    defer cancel()

    id, err := c.ParamsInt("id")
    if err != nil {
        h.logger.Error("invalid ticket ID", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("invalid ticket ID"))
    }

    ticket, err := h.repo.GetOne(ctx, uint(id))
    if err != nil {
        h.logger.Error("failed to get ticket from DB", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to get ticket from DB"))
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": response.OK(),
        "data":   ticket,
    })

}

func (h *TicketHandlers) CreateOne(c *fiber.Ctx) error {

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

    defer cancel()

    ticket := &model.Ticket{}

    if err := c.BodyParser(ticket); err != nil {
        h.logger.Error("failed to parse request body", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to parse request body"))
    }

    createdTicket, err := h.repo.CreateOne(ctx, ticket)
    if err != nil {
        h.logger.Error("failed to create ticket", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to create ticket"))
    }

    h.logger.Info("ticket created successfully")
    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": response.OK(),
        "data":   createdTicket,
    })
}

func (h *TicketHandlers) UpdateOne(c *fiber.Ctx) error {

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

    defer cancel()

    id, err := c.ParamsInt("id")
    if err != nil {
        h.logger.Error("invalid ticket ID", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("invalid ticket ID"))
    }

    updateData := make(map[string]interface{})
    if err := c.BodyParser(&updateData); err != nil {
        h.logger.Error("failed to parse JSON", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to parse JSON"))
    }

    updated, err := h.repo.UpdateOne(ctx, uint(id), updateData)
    if err != nil {
        h.logger.Error("failed to update ticket", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to update ticket"))
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": response.OK(),
        "data":   updated,
    })
}

func (h *TicketHandlers) DeleteOne(c *fiber.Ctx) error {

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

    defer cancel()

    id, err := c.ParamsInt("id")
    if err != nil {
        h.logger.Error("invalid ticket ID", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("invalid ticket ID"))
    }

    if err := h.repo.DeleteOne(ctx, uint(id)); err != nil {
        h.logger.Error("ticket not found", sl.Err(err))
        return c.Status(fiber.StatusBadRequest).JSON(response.Error("ticket not found"))
    }

    h.logger.Info("ticket deleted successfully")
    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": response.OK(),
        "data":   "deleted",
    })
}