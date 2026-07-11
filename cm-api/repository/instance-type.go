package repository

import (
	"cm-api/models"
	"context"
	"errors"
	"log"

	"gorm.io/gorm"
)

type InstanceTypeRepository interface {
	Create(ctx context.Context, instanceType *models.InstanceType) error
	List(ctx context.Context) ([]models.InstanceType, error)
	FindByID(ctx context.Context, id uint) (*models.InstanceType, error)
	FindBySpec(ctx context.Context, cpu string, ram string) (*models.InstanceType, error)
}

type instanceTypeRepository struct {
	db *gorm.DB
}

func NewInstanceTypeRepository(db *gorm.DB) InstanceTypeRepository {
	return &instanceTypeRepository{db: db}
}

func (r *instanceTypeRepository) Create(
	ctx context.Context,
	instanceType *models.InstanceType,
) error {
	return r.db.WithContext(ctx).Create(instanceType).Error
}

func (r *instanceTypeRepository) List(
	ctx context.Context,
) ([]models.InstanceType, error) {
	var instanceTypes []models.InstanceType
	err := r.db.WithContext(ctx).
		Order("cpu asc, ram asc").
		Find(&instanceTypes).Error
	return instanceTypes, err
}

func (r *instanceTypeRepository) FindByID(
	ctx context.Context,
	id uint,
) (*models.InstanceType, error) {
	var instanceType models.InstanceType
	err := r.db.WithContext(ctx).First(&instanceType, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &instanceType, err
}

func (r *instanceTypeRepository) FindBySpec(
	ctx context.Context,
	cpu string,
	ram string,
) (*models.InstanceType, error) {
	var it models.InstanceType
	err := r.db.WithContext(ctx).
		Where("cpu = ? AND ram = ?", cpu, ram).
		First(&it).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &it, err
}

func SeedInstanceTypes(
	ctx context.Context,
	repo InstanceTypeRepository,
) error {

	instanceTypes := []models.InstanceType{
		{CPU: "256m", RAM: "256Mi", Order: 1},
		{CPU: "256m", RAM: "512Mi", Order: 2},
		{CPU: "512m", RAM: "512Mi", Order: 3},
		{CPU: "512m", RAM: "1Gi", Order: 4},
		{CPU: "1", RAM: "1Gi", Order: 5},
		{CPU: "1", RAM: "2Gi", Order: 6},
		{CPU: "2", RAM: "2Gi", Order: 7},
		{CPU: "2", RAM: "4Gi", Order: 8},
		{CPU: "1", RAM: "512Mi", Order: 9},
		{CPU: "2", RAM: "3Gi", Order: 10},
		{CPU: "2", RAM: "6Gi", Order: 11},
		{CPU: "2", RAM: "8Gi", Order: 12},
		{CPU: "4", RAM: "8Gi", Order: 13},
		{CPU: "4", RAM: "16Gi", Order: 14},
	}

	for _, spec := range instanceTypes {
		existing, err := repo.FindBySpec(ctx, spec.CPU, spec.RAM)
		if err != nil {
			return err
		}

		if existing != nil {
			continue
		}

		if err := repo.Create(ctx, &spec); err != nil {
			return err
		}

		log.Printf("Created InstanceType cpu=%s ram=%s", spec.CPU, spec.RAM)
	}

	return nil
}
