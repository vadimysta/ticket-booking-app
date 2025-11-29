package repository

import (
	"context"

	"github.com/vadimysta/ticket-booking-app/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	base *baseRepo
}

func NewUserRepository(db *gorm.DB) *UserRepository {

	return &UserRepository{base: &baseRepo{db: db}}

}

func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) error {

	if err := r.base.db.WithContext(ctx).Create(user).Error; err != nil {
		return err
	}

	return nil

}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {

	u := &model.User{}

	if err := r.base.db.WithContext(ctx).Where("email = ?", email).First(u).Error; err != nil {
		return nil, err
	}

	return u, nil

}

func (r *UserRepository) FindByID(ctx context.Context, id uint) (*model.User, error) {

	u := &model.User{}

	if err := r.base.db.WithContext(ctx).Where("id = ?", id).First(u).Error; err != nil {
		return nil, err
	}

	return u, nil

}