package repository

import (
	"cm-api/models"
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type ServiceStatusEventRepository interface {
	Create(ctx context.Context, event *models.ServiceStatusEvent) error
	ListLatestByService(ctx context.Context, serviceID uint) ([]models.ServiceStatusEvent, error)
	LastEventMatches(
		ctx context.Context,
		serviceID uint,
		eventType models.ServiceEventType,
		message string,
	) (bool, error)
	IsLastEventOfTypesByID(
		eventID uint,
		types []models.ServiceEventType,
	) (struct {
		ServiceID  uint
		OccurredAt time.Time
		Type       string
	}, bool, error)
	GetByID(
		ctx context.Context,
		id uint,
	) (*models.ServiceStatusEvent, error)
	GetLatestByTypes(
		ctx context.Context,
		serviceID uint,
		eventTypes []models.ServiceEventType,
	) (*models.ServiceStatusEvent, error)
}

type serviceStatusEventRepository struct {
	db *gorm.DB
}

func NewServiceStatusEventRepository(db *gorm.DB) ServiceStatusEventRepository {
	return &serviceStatusEventRepository{
		db: db,
	}
}

func (r *serviceStatusEventRepository) Create(
	ctx context.Context,
	event *models.ServiceStatusEvent,
) error {
	event.PopulateDerivedFields()
	if err := r.db.WithContext(ctx).Create(event).Error; err != nil {
		return err
	}
	return nil
}

func (r *serviceStatusEventRepository) ListLatestByService(
	ctx context.Context,
	serviceID uint,
) ([]models.ServiceStatusEvent, error) {
	var events []models.ServiceStatusEvent

	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		Order("created_at DESC").
		Limit(20).
		Find(&events).
		Error

	for i := range events {
		events[i].PopulateDerivedFields()
	}

	return events, err
}

func (r *serviceStatusEventRepository) LastEventMatches(
	ctx context.Context,
	serviceID uint,
	eventType models.ServiceEventType,
	message string,
) (bool, error) {
	var lastEvent models.ServiceStatusEvent

	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		Order("occurred_at DESC").
		Limit(1).
		Take(&lastEvent).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}

	// Type must always match
	if lastEvent.Type != eventType {
		return false, nil
	}

	// For autoscaling events, message must also match
	if lastEvent.Category == models.CategoryScaling {
		return lastEvent.Message == message, nil
	}

	return true, nil
}

func (r *serviceStatusEventRepository) IsLastEventOfTypesByID(
	eventID uint,
	types []models.ServiceEventType,
) (struct {
	ServiceID  uint
	OccurredAt time.Time
	Type       string
}, bool, error) {

	// Step 1: fetch minimal event data
	var event struct {
		ServiceID  uint
		OccurredAt time.Time
		Type       string
	}

	err := r.db.Model(&models.ServiceStatusEvent{}).
		Select("service_id, occurred_at", "type").
		Where("id = ?", eventID).
		Take(&event).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return event, false, nil
		}
		return event, false, err
	}

	// Step 2: check for newer events
	var newerCount int64

	err = r.db.Model(&models.ServiceStatusEvent{}).
		Where("service_id = ?", event.ServiceID).
		Where("type IN ?", types).
		Where("occurred_at > ?", event.OccurredAt).
		Count(&newerCount).Error

	if err != nil {
		return event, false, err
	}

	return event, newerCount == 0, nil
}

func (r *serviceStatusEventRepository) GetByID(
	ctx context.Context,
	id uint,
) (*models.ServiceStatusEvent, error) {

	var event models.ServiceStatusEvent

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&event).
		Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	event.PopulateDerivedFields()

	return &event, nil
}

func (r *serviceStatusEventRepository) GetLatestByTypes(
	ctx context.Context,
	serviceID uint,
	eventTypes []models.ServiceEventType,
) (*models.ServiceStatusEvent, error) {

	if len(eventTypes) == 0 {
		return nil, nil
	}

	var event models.ServiceStatusEvent

	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		Where("type IN ?", eventTypes).
		Order("occurred_at DESC").
		Limit(1).
		First(&event).
		Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	event.PopulateDerivedFields()

	return &event, nil
}
