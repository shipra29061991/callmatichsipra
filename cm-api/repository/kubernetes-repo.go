package repository

import (
	"cm-api/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

type KubernetesEventRepository struct {
	db *gorm.DB
}

func NewKubernetesEventRepository(db *gorm.DB) *KubernetesEventRepository {
	return &KubernetesEventRepository{db: db}
}

func (r *KubernetesEventRepository) InsertIfNotExists(
	ctx context.Context,
	event *models.KubernetesEvent,
) (bool, error) {
	var existing models.KubernetesEvent

	err := r.db.WithContext(ctx).
		Where(`
			service_id = ?
			AND kind = ?
			AND name = ?
			AND resource_version = ?
		`,
			event.ServiceID,
			event.Kind,
			event.Name,
			event.ResourceVersion,
		).
		Limit(1).
		Take(&existing).Error

	// Already exists → do not insert
	if err == nil {
		return false, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}

	// Not found → insert
	if err := r.db.WithContext(ctx).Create(event).Error; err != nil {
		return false, err
	}

	return true, nil
}

// func (r *KubernetesEventRepository) InsertIfNotExists(
// 	ctx context.Context,
// 	event *models.KubernetesEvent,
// ) (bool, error) {
// 	err := r.db.WithContext(ctx).
// 		Clauses(clause.OnConflict{
// 			Columns: []clause.Column{
// 				{Name: "service_id"},
// 				{Name: "kind"},
// 				{Name: "resource_version"},
// 				{Name: "name"},
// 			},
// 			DoNothing: true,
// 		}).
// 		Create(event).Error

// 	if err != nil {
// 		return false, err
// 	}

// 	// RowsAffected == 1 → inserted
// 	// RowsAffected == 0 → conflict (already exists)
// 	return r.db.RowsAffected == 1, nil
// }
