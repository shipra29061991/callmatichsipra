package repository

import (
	"cm-api/models"
	"context"

	"gorm.io/gorm"
)

type ReplicaSetRepository struct {
	db *gorm.DB
}

func NewReplicaSetRepository(db *gorm.DB) *ReplicaSetRepository {
	return &ReplicaSetRepository{db: db}
}

// CreateReplicaSet inserts a new ReplicaSet record
func (r *ReplicaSetRepository) CreateReplicaSet(ctx context.Context, rs *models.ReplicaSet) error {
	return r.db.WithContext(ctx).Create(rs).Error
}

// UpdateReplicaSetStatus updates the status of a ReplicaSet by uniqueID
func (r *ReplicaSetRepository) UpdateReplicaSetStatus(ctx context.Context, uniqueID string, status models.ReplicaSetStatus) error {
	return r.db.WithContext(ctx).
		Model(&models.ReplicaSet{}).
		Where("unique_id = ?", uniqueID).
		Update("status", status).Error
}

// SetLiveReplicaSet sets all ReplicaSets with status 'live' for a service to 'rollback', then sets the given uniqueID to 'live'.
func (r *ReplicaSetRepository) SetLiveReplicaSet(ctx context.Context, serviceID uint, uniqueID string) error {
	tx := r.db.WithContext(ctx).Begin()

	// Set all current live ReplicaSets for this service to rollback
	if err := tx.Model(&models.ReplicaSet{}).
		Where("service_id = ? AND status = ?", serviceID, models.VersionLive).
		Update("status", models.VerionRollback).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Set all upcoming replicasets to aborted
	if err := tx.Model(&models.ReplicaSet{}).
		Where("service_id = ? AND status = ?", serviceID, models.VersionUpcoming).
		Update("status", models.VersionAborted).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Set the specified ReplicaSet to live
	if err := tx.Model(&models.ReplicaSet{}).
		Where("unique_id = ?", uniqueID).
		Update("status", models.VersionLive).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}
