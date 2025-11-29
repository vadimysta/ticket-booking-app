package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/vadimysta/ticket-booking-app/internal/model"
)

type EventRepository struct {
	base *baseRepo
}

func NewEventRepository(db *gorm.DB) *EventRepository {

	return &EventRepository{base: &baseRepo{db: db}}

}

func (r *EventRepository) GetMany(ctx context.Context) ([]*model.Event, error) {

	events := []*model.Event{}

	if err := r.base.db.WithContext(ctx).Find(&events).Error; err != nil {
		return nil, err
	}

	return events, nil

}

func (r *EventRepository) GetOne(ctx context.Context, eventId uint) (*model.Event, error) {

	event := &model.Event{}

	if err := r.base.db.WithContext(ctx).First(event, eventId).Error; err != nil {
		return nil, err
	}

	return event, nil

}

func (r *EventRepository) CreateOne(ctx context.Context, event *model.Event) (*model.Event, error) {

	if err := r.base.db.WithContext(ctx).Create(event).Error; err != nil {
		return nil, err
	}

	return event, nil

}

func (r *EventRepository) UpdateOne(ctx context.Context, eventId uint, updateData map[string]interface{}) (*model.Event, error) {

	event := &model.Event{}
	if err := r.base.db.WithContext(ctx).First(event, eventId).Error; err != nil {
		return nil, err
	}

	if err := r.base.db.WithContext(ctx).Model(event).Updates(updateData).Error; err != nil {
		return nil, err
	}

	return event, nil

}

func (r *EventRepository) DeleteOne(ctx context.Context, eventId uint) error {

	if err := r.base.db.WithContext(ctx).Delete(&model.Event{}, eventId).Error; err != nil {
		return err
	}

	return nil

}
