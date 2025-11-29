package app

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/vadimysta/ticket-booking-app/internal/config"
	"github.com/vadimysta/ticket-booking-app/internal/http-server/handlers"
	"github.com/vadimysta/ticket-booking-app/internal/middleware"
	"github.com/vadimysta/ticket-booking-app/internal/repository"
)

type App struct {
	Fiber *fiber.App
	Config config.Config
	Logger slog.Logger
	Handlers handlers.Handlers
}

func New(config *config.Config, logger *slog.Logger, repos *repository.Repositories) *App {
    app := App{
        Fiber:   fiber.New(),
        Config:  *config,
        Logger:  *logger,
        Handlers: *handlers.NewHandlers(repos.Events, repos.Tickets, repos.User, logger),
    }

    app.SetupMiddleware()

    app.SetupRoutes()

    return &app
}

func (a *App) SetupMiddleware() {

	a.Fiber.Use(fiberLogger.New())

    a.Fiber.Use("/api", middleware.JWTMiddleware())

}


func (a *App) SetupRoutes() {

    auth := a.Fiber.Group("/auth")
    auth.Post("/login", a.Handlers.Auth.Login)

    users := a.Fiber.Group("/users")
    users.Post("/", a.Handlers.User.CreateUser)
    users.Get("/email", a.Handlers.User.FindByEmail)
    users.Get("/:id", a.Handlers.User.FindByID)

    api := a.Fiber.Group("/api", middleware.JWTMiddleware())

    events := api.Group("/events")
    events.Get("/", a.Handlers.Event.GetMany)
    events.Get("/:id", a.Handlers.Event.GetOne)
    events.Post("/", a.Handlers.Event.CreateOne)
    events.Put("/:id", a.Handlers.Event.UpdateOne)
    events.Delete("/:id", a.Handlers.Event.DeleteOne)

    tickets := api.Group("/tickets")
    tickets.Get("/", a.Handlers.Ticket.GetMany)
    tickets.Get("/:id", a.Handlers.Ticket.GetOne)
    tickets.Post("/", a.Handlers.Ticket.CreateOne)
    tickets.Put("/:id", a.Handlers.Ticket.UpdateOne)
    tickets.Delete("/:id", a.Handlers.Ticket.DeleteOne)

}



func (a *App) Server() error {

	addr := a.Config.HTTPServer.Address

	a.Logger.Info("Starting server", "address", addr)

	return a.Fiber.Listen(addr)

}