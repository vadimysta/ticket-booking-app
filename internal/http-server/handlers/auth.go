package handlers

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vadimysta/ticket-booking-app/internal/lib/api/response"
	"github.com/vadimysta/ticket-booking-app/internal/lib/crypto/hash"
	"github.com/vadimysta/ticket-booking-app/internal/lib/jwt"
	"github.com/vadimysta/ticket-booking-app/internal/lib/logger/sl"
	"github.com/vadimysta/ticket-booking-app/internal/model"
)

type AuthHandlers struct {
	repo model.UserRepository
	logger *slog.Logger
}

func NewAuthHandlers(repo model.UserRepository, logger *slog.Logger) *AuthHandlers {

	return &AuthHandlers{repo: repo, logger: logger}

}

func (a *AuthHandlers) Login(c *fiber.Ctx) error {

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))

	defer cancel()

	var req model.User
 
	if err := c.BodyParser(&req); err != nil {
		a.logger.Error("failed to parse request body", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("invalid to request"))
	}

	user, err := a.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		a.logger.Error("failed to by email", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("user not found"))
	}

	if err := hash.CompareUserPassword(req.Password, user.PasswordHash); err != nil {
		a.logger.Error("error to compare password", "error", sl.Err(err))

		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("wrong password"))
	}

	accessToken, err := jwt.GenerationAccessToken(user.ID, user.Role)
	if err != nil {
		a.logger.Error("failed to create access token", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("invalid to create token"))
	}

	refreshToken, err := jwt.GenerationRefreshToken(user.ID)
	if err != nil {
		a.logger.Error("failed to create refresh token", "error", sl.Err(err))

		return c.Status(fiber.StatusBadRequest).JSON(response.Error("invalid to create token"))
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
		"access": accessToken,
		"refresh": refreshToken,
	})

}