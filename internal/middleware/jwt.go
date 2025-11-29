package middleware

import (
	"strings"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/vadimysta/ticket-booking-app/internal/lib/api/response"
	jwtLib "github.com/vadimysta/ticket-booking-app/internal/lib/jwt"
)

func JWTMiddleware() fiber.Handler {

	return func (c *fiber.Ctx) error {

		auth := c.Get("Authorization")
		if auth == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(response.Error("invalid to request JWT token"))
		}

		tokenString := strings.TrimPrefix(auth, "Bearer ")

		token, err := jwt.ParseWithClaims(tokenString, &jwtLib.AccessClaims{}, func(t *jwt.Token) (interface{}, error) {
            return []byte(os.Getenv("ACCESS_SECRET")), nil
        })

        if err != nil || !token.Valid {
            return c.Status(fiber.StatusUnauthorized).JSON(response.Error("invalid token"))
        }

        claims := token.Claims.(*jwtLib.AccessClaims)

        c.Locals("user_id", claims.UserID)
        c.Locals("role", claims.Role)
		
		return c.Next()

	}

}