package handlers

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vadimysta/ticket-booking-app/internal/lib/api/response"
	"github.com/vadimysta/ticket-booking-app/internal/lib/crypto/hash"
	"github.com/vadimysta/ticket-booking-app/internal/lib/logger/sl"
	"github.com/vadimysta/ticket-booking-app/internal/model"
	"github.com/vadimysta/ticket-booking-app/internal/lib/validator"
)

type UserHandlers struct {
	repo   model.UserRepository
	logger *slog.Logger
}

func NewUserHandlers(repo model.UserRepository, logger *slog.Logger) *UserHandlers {
	return &UserHandlers{repo: repo, logger: logger}
}

func (h *UserHandlers) CreateUser(c *fiber.Ctx) error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var req model.User

	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to parse request body"))
	}

	if err := validator.ValidateUser(&req); err != nil {
    	return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to validate"))
	}

	hash, err := hash.HashUserPassword(req.Password)
	if err != nil {
		h.logger.Error("failed to hash password user", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("error to hash password"))
	}

	user := &model.User{
		Email:        req.Email,
        PasswordHash: hash,
        Role:         req.Role,
        IsActive:     req.IsActive,
	}

	if err := h.repo.CreateUser(ctx, user); err != nil {
		h.logger.Error("failed to create user", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to create user"))
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  response.OK(),
		"id": user.ID,
		"message": "User created successfully",
	})

}

func (h *UserHandlers) FindByEmail(c *fiber.Ctx) error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var req struct {
		Email string `json:"email"`
	}

	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to parse request body"))
	}

	user, err := h.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		h.logger.Error("failed to by email", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("user not found"))
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"user": fiber.Map{
			"id":         user.ID,
			"email":      user.Email,
			"role":       user.Role,
			"is_active":  user.IsActive,
			"created_at": user.CreatedAt,
		},
	})
}

func (h *UserHandlers) FindByID(c *fiber.Ctx) error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	id, err := c.ParamsInt("id")
	if err != nil {
		h.logger.Error("invalid user id", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("failed to parse id body"))
	}

	user, err := h.repo.FindByID(ctx, uint(id))
	if err != nil {
		h.logger.Error("failed to by id", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("user not found"))
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": response.OK(),
		"user": fiber.Map{
			"id":         user.ID,
			"email":      user.Email,
			"role":       user.Role,
			"is_active":  user.IsActive,
			"created_at": user.CreatedAt,
		},
	})

}