package model

import (
	"context"
	"time"
)

type Event struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Locations string    `json:"locations"`
	Date      time.Time `json:"date"`
	CreatedAt time.Time `json:"createdat"`
	UpdatedAt time.Time `json:"updateat"`
}

type EventRepository interface {
	GetMany(ctx context.Context) ([]*Event, error)
	GetOne(ctx context.Context, eventId uint) (*Event, error)
	CreateOne(ctx context.Context, event *Event) (*Event, error)
	UpdateOne(ctx context.Context, eventId uint, updateData map[string]interface{}) (*Event, error)
	DeleteOne(ctx context.Context, eventId uint) error
}
