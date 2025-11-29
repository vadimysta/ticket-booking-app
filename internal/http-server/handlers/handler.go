package handlers

import (
    "log/slog"

    "github.com/vadimysta/ticket-booking-app/internal/model"
)

type Handlers struct {
    Event  *EventHandlers
    Ticket *TicketHandlers
    User *UserHandlers
    Auth *AuthHandlers
}

func NewHandlers(eventRepo model.EventRepository, ticketRepo model.TicketRepository, userRepo model.UserRepository, logger *slog.Logger) *Handlers {
    return &Handlers{
        Event:  NewEventHandler(eventRepo, logger),
        Ticket: NewTicketHandler(ticketRepo, logger),
        User: NewUserHandlers(userRepo, logger),
        Auth: NewAuthHandlers(userRepo, logger),
    }
}