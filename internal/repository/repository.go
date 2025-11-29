package repository

import "gorm.io/gorm"

type baseRepo struct {
    db *gorm.DB
}

type Repositories struct {
    Events  *EventRepository
    Tickets *TicketRepository
    User *UserRepository
}

func NewRepositories(db *gorm.DB) *Repositories {
    b := &baseRepo{db: db}
    return &Repositories{
        Events:  &EventRepository{base: b},
        Tickets: &TicketRepository{base: b},
        User: &UserRepository{base: b},
    }
}