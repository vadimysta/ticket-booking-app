package model

import (
	"time"
	"context"
)

type User struct {
	ID uint `json:"id"`
	Email string `json:"email"`
	Password string `json:"password"`
	PasswordHash string `json:"-"`
	Role string `json:"role"`
	IsActive bool `json:"id_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uint) (*User, error)
}