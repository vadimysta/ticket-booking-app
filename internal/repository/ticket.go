package repository

import (
	"context"

	"github.com/vadimysta/ticket-booking-app/internal/model"

	"gorm.io/gorm"
)

type TicketRepository struct {
	base *baseRepo
}

func NewTicketRepository(db *gorm.DB) *TicketRepository {
	return &TicketRepository{base: &baseRepo{db: db}}
}

func (r *TicketRepository) GetMany(ctx context.Context) ([]*model.Ticket, error) {

	tickets := []*model.Ticket{}

	if err := r.base.db.WithContext(ctx).Find(&tickets).Error; err != nil {
		return nil, err
	}

	return tickets, nil

}

func (r *TicketRepository) GetOne(ctx context.Context, ticketId uint) (*model.Ticket, error) {

	ticket := &model.Ticket{}

	if err := r.base.db.WithContext(ctx).First(ticket, ticketId).Error; err != nil {
		return nil, err
	}

	return ticket, nil

}

func (r *TicketRepository) CreateOne(ctx context.Context, ticket *model.Ticket) (*model.Ticket, error) {

	if err := r.base.db.WithContext(ctx).Create(ticket).Error; err != nil {
		return nil, err
	}

	if err := r.base.db.WithContext(ctx).Preload("Event").First(ticket, ticket.ID).Error; err != nil {
		return nil, err
	}

	return ticket, nil

}

func (r *TicketRepository) UpdateOne(ctx context.Context, ticketId uint, updateData map[string]interface{}) (*model.Ticket, error) {

	ticket := &model.Ticket{}
	if err := r.base.db.WithContext(ctx).First(ticket, ticketId).Error; err != nil {
		return nil, err
	}

	if err := r.base.db.WithContext(ctx).Model(ticket).Updates(updateData).Error; err != nil {
		return nil, err
	}

	return ticket, nil

}

func (r *TicketRepository) DeleteOne(ctx context.Context, ticketId uint) error {

	if err := r.base.db.WithContext(ctx).Delete(&model.Ticket{}, ticketId).Error; err != nil {
		return err
	}

	return nil

}