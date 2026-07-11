package repository

import (
	"cm-api/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

type SourceRangeRepository interface {
	BulkCreate(ctx context.Context, ranges []models.SourceRange) error
	ReconcileByServiceID(
		ctx context.Context,
		tx *gorm.DB,
		serviceID uint,
		newRanges []string,
	) (changed bool, err error)
	GetByServiceID(ctx context.Context, serviceID uint) ([]models.SourceRange, error)
}

type sourceRangeRepository struct {
	db *gorm.DB
}

func NewSourceRangeRepository(db *gorm.DB) SourceRangeRepository {
	return &sourceRangeRepository{db: db}
}

func (r *sourceRangeRepository) BulkCreate(
	ctx context.Context,
	ranges []models.SourceRange,
) error {
	if len(ranges) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).
		Create(&ranges).
		Error
}

func (r *sourceRangeRepository) GetByServiceID(
	ctx context.Context,
	serviceID uint,
) ([]models.SourceRange, error) {
	var ranges []models.SourceRange

	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		Order("id asc").
		Find(&ranges).
		Error

	return ranges, err
}

// func (r *sourceRangeRepository) ReconcileByServiceID(
// 	ctx context.Context,
// 	serviceID uint,
// 	newRanges []string,
// ) (bool, error) {

// 	tx := r.db.WithContext(ctx).Begin()
// 	if tx.Error != nil {
// 		return false, tx.Error
// 	}
// 	defer func() {
// 		if r := recover(); r != nil {
// 			tx.Rollback()
// 			panic(r)
// 		}
// 	}()

// 	// Fetch existing ranges
// 	var existing []models.SourceRange
// 	if err := tx.
// 		Where("service_id = ?", serviceID).
// 		Find(&existing).
// 		Error; err != nil {
// 		tx.Rollback()
// 		return false, err
// 	}

// 	existingMap := make(map[string]models.SourceRange)
// 	for _, r := range existing {
// 		existingMap[r.Range] = r
// 	}

// 	newSet := make(map[string]struct{})
// 	for _, r := range newRanges {
// 		newSet[r] = struct{}{}
// 	}

// 	var toCreate []models.SourceRange
// 	var toDeleteIDs []uint

// 	// Identify creations
// 	for _, r := range newRanges {
// 		if _, exists := existingMap[r]; !exists {
// 			toCreate = append(toCreate, models.SourceRange{
// 				ServiceID: serviceID,
// 				Range:     r,
// 			})
// 		}
// 	}

// 	// Identify deletions
// 	for _, r := range existing {
// 		if _, exists := newSet[r.Range]; !exists {
// 			toDeleteIDs = append(toDeleteIDs, r.ID)
// 		}
// 	}

// 	changed := false

// 	if len(toCreate) > 0 {
// 		if err := tx.Create(&toCreate).Error; err != nil {
// 			tx.Rollback()
// 			return false, err
// 		}
// 		changed = true
// 	}

// 	if len(toDeleteIDs) > 0 {
// 		if err := tx.
// 			Where("id IN ?", toDeleteIDs).
// 			Delete(&models.SourceRange{}).
// 			Error; err != nil {
// 			tx.Rollback()
// 			return false, err
// 		}
// 		changed = true
// 	}

// 	if err := tx.Commit().Error; err != nil {
// 		return false, err
// 	}

// 	return changed, nil
// }

func (r *sourceRangeRepository) ReconcileByServiceID(
	ctx context.Context,
	tx *gorm.DB,
	serviceID uint,
	newRanges []string,
) (bool, error) {

	if tx == nil {
		return false, errors.New("nil transaction passed to ReconcileByServiceID")
	}

	tx = tx.WithContext(ctx)

	// Fetch existing ranges
	var existing []models.SourceRange
	if err := tx.
		Where("service_id = ?", serviceID).
		Find(&existing).
		Error; err != nil {
		return false, err
	}

	existingMap := make(map[string]models.SourceRange)
	for _, r := range existing {
		existingMap[r.Range] = r
	}

	newSet := make(map[string]struct{})
	for _, r := range newRanges {
		newSet[r] = struct{}{}
	}

	var toCreate []models.SourceRange
	var toDeleteIDs []uint

	// Identify creations
	for _, r := range newRanges {
		if _, exists := existingMap[r]; !exists {
			toCreate = append(toCreate, models.SourceRange{
				ServiceID: serviceID,
				Range:     r,
			})
		}
	}

	// Identify deletions
	for _, r := range existing {
		if _, exists := newSet[r.Range]; !exists {
			toDeleteIDs = append(toDeleteIDs, r.ID)
		}
	}

	changed := false

	if len(toCreate) > 0 {
		if err := tx.Create(&toCreate).Error; err != nil {
			return false, err
		}
		changed = true
	}

	if len(toDeleteIDs) > 0 {
		if err := tx.
			Where("id IN ?", toDeleteIDs).
			Delete(&models.SourceRange{}).
			Error; err != nil {
			return false, err
		}
		changed = true
	}

	return changed, nil
}
