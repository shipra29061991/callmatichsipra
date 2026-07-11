package repository

import (
	"cm-api/dto"
	"cm-api/models"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type ServiceRepository interface {
	Create(service *models.Service) error
	GetByID(id uint) (*models.Service, error)
	GetByName(name string) (*models.Service, error)
	FindGitHubAutoDeployServices(ctx context.Context, owner string, repoNames []string, branch string) ([]models.Service, error)
	FindGitLabAutoDeployServices(ctx context.Context, repoNames []string, branch string) ([]models.Service, error)
	FindBitbucketAutoDeployServices(ctx context.Context, repoNames []string, branch string) ([]models.Service, error)
	List(ctx context.Context,
		projectID *uint,
		userID *uint) ([]models.Service, error)
	UpdatePublicUrl(serviceID uint, publicUrl string) error
	UpdatePrivateUrl(serviceID uint, privateUrl string) error
	CheckUnique(name string, namespace string) error
	IncrementImageTagAndGet(ctx context.Context, serviceID uint) (int, error)
	Update(
		ctx context.Context,
		serviceID uint,
		dto dto.UpdateServiceDTO,
	) (bool, error)
	GetImageTag(
		ctx context.Context,
		serviceID uint,
	) (int, error)
	DeleteByID(id uint) error
	UpdateCommit(
		ctx context.Context,
		serviceID uint,
		commit string,
	) error
	GetCommit(
		ctx context.Context,
		serviceId uint,
	) (string, error)
	GetNamespaceById(ctx context.Context, serviceId uint) (string, error)
	GetServiceStatusByID(
		ctx context.Context,
		serviceID uint,
	) (models.ServiceStatus, error)
	UpdateServiceStatus(
		ctx context.Context,
		serviceId uint,
		serviceStatus models.ServiceStatus) error
	UpdateActiveTagToImageTag(ctx context.Context, serviceID uint) error
	GetServiceSecondaryStatus(
		ctx context.Context,
		serviceID uint,
	) (models.ServiceSecondaryStatus, error)
	UpdateServiceSecondaryStatus(ctx context.Context, serviceId uint, serviceStatus models.ServiceSecondaryStatus) error
	GetCmIdByServiceID(ctx context.Context, serviceId uint) (string, error)
}

type serviceRepository struct {
	db                    *gorm.DB
	sourceRangeRepository SourceRangeRepository
}

func NewServiceRepository(db *gorm.DB) ServiceRepository {
	return &serviceRepository{
		db:                    db,
		sourceRangeRepository: NewSourceRangeRepository(db),
	}
}

func (r *serviceRepository) Create(service *models.Service) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		// Optional: check for duplicate service name
		var count int64
		if err := tx.Model(&models.Service{}).
			Where("name = ?", service.Name).
			Count(&count).Error; err != nil {
			return err
		}

		if count > 0 {
			return fmt.Errorf("service with name '%s' already exists", service.Name)
		}

		// Create service
		if err := tx.Create(service).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *serviceRepository) GetByID(id uint) (*models.Service, error) {
	var service models.Service
	err := r.db.
		Preload("InstanceRequest").
		Preload("InstanceLimit").
		First(&service, id).Error

	if err != nil {
		return nil, err
	}

	return &service, nil
}

func (r *serviceRepository) GetByName(name string) (*models.Service, error) {
	var service models.Service
	err := r.db.
		Preload("InstanceRequest").
		Preload("InstanceLimit").
		Where("name = ?", name).
		First(&service).Error

	if err != nil {
		return nil, err
	}

	return &service, nil
}

func (r *serviceRepository) FindGitHubAutoDeployServices(
	ctx context.Context,
	owner string,
	repoNames []string,
	branch string,
) ([]models.Service, error) {
	var services []models.Service
	if len(repoNames) == 0 {
		return services, nil
	}

	err := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Joins("JOIN service_settings ON service_settings.service_id = services.id").
		Joins("JOIN providers ON providers.id = services.source_provider").
		Joins("JOIN github_installations ON github_installations.id = providers.installation_id").
		Where("service_settings.auto_deploy = ?", true).
		Where("services.branch = ?", branch).
		Where("LOWER(github_installations.username) = LOWER(?)", owner).
		Where("LOWER(services.git_hub_repository) IN ?", repoNames).
		Order("services.created_at DESC").
		Find(&services).Error

	return services, err
}

func (r *serviceRepository) FindGitLabAutoDeployServices(
	ctx context.Context,
	repoNames []string,
	branch string,
) ([]models.Service, error) {
	var services []models.Service
	if len(repoNames) == 0 {
		return services, nil
	}

	err := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Joins("JOIN service_settings ON service_settings.service_id = services.id").
		Joins("JOIN providers ON providers.id = services.source_provider").
		Where("service_settings.auto_deploy = ?", true).
		Where("services.branch = ?", branch).
		Where("(LOWER(providers.name) = ? OR LOWER(providers.app_slug) = ?)", "gitlab", "gitlab").
		Where("LOWER(services.git_hub_repository) IN ?", repoNames).
		Order("services.created_at DESC").
		Find(&services).Error

	return services, err
}

func (r *serviceRepository) FindBitbucketAutoDeployServices(
	ctx context.Context,
	repoNames []string,
	branch string,
) ([]models.Service, error) {
	var services []models.Service
	if len(repoNames) == 0 {
		return services, nil
	}

	err := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Joins("JOIN service_settings ON service_settings.service_id = services.id").
		Joins("JOIN providers ON providers.id = services.source_provider").
		Where("service_settings.auto_deploy = ?", true).
		Where("services.branch = ?", branch).
		Where("(LOWER(providers.name) = ? OR LOWER(providers.app_slug) = ?)", "bitbucket", "bitbucket").
		Where("LOWER(services.git_hub_repository) IN ?", repoNames).
		Order("services.created_at DESC").
		Find(&services).Error

	return services, err
}

func (r *serviceRepository) List(
	ctx context.Context,
	projectID *uint,
	userID *uint,
) ([]models.Service, error) {

	var services []models.Service

	q := r.db.WithContext(ctx)

	if projectID != nil {
		q = q.Where("project_id = ?", *projectID)
	}

	if userID != nil {
		q = q.Where("user_id = ?", *userID)
	}

	err := q.
		Preload("InstanceRequest").
		Preload("InstanceLimit").
		Order("created_at DESC").
		Find(&services).Error

	return services, err
}

// UpdateActiveTagToImageTag sets ActiveTag = ImageTag for the given service
func (r *serviceRepository) UpdateActiveTagToImageTag(ctx context.Context, serviceID uint) error {
	return r.db.WithContext(ctx).Model(&models.Service{}).
		Where("id = ?", serviceID).
		UpdateColumn("active_tag", gorm.Expr("image_tag")).Error
}

func (r *serviceRepository) UpdatePublicUrl(
	serviceID uint,
	publicUrl string,
) error {

	if publicUrl == "" {
		return fmt.Errorf("publicUrl cannot be empty")
	}

	result := r.db.
		Model(&models.Service{}).
		Where("id = ?", serviceID).
		Updates(map[string]interface{}{
			"public_url": publicUrl,
			"is_public":  true,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *serviceRepository) UpdatePrivateUrl(
	serviceID uint,
	privateUrl string,
) error {

	if privateUrl == "" {
		return fmt.Errorf("privateUrl cannot be empty")
	}

	result := r.db.
		Model(&models.Service{}).
		Where("id = ?", serviceID).
		Update("private_url", privateUrl)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *serviceRepository) CheckUnique(name string, namespace string) error {

	var count int64

	err := r.db.
		Model(&models.Service{}).
		Where("name = ? AND namespace = ?", name, namespace).
		Count(&count).
		Error
	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("service with same name and namespace already exists")
	}
	return nil
}

func (r *serviceRepository) UpdateServiceStatus(ctx context.Context, serviceId uint, serviceStatus models.ServiceStatus) error {

	err := r.db.WithContext(ctx).Model(&models.Service{}).
		Where("id = ?", serviceId).
		UpdateColumn("service_status", serviceStatus).Error

	return err

}

func (r *serviceRepository) GetServiceStatusByID(
	ctx context.Context,
	serviceID uint,
) (models.ServiceStatus, error) {
	var status struct {
		ServiceStatus models.ServiceStatus `gorm:"column:service_status"`
	}

	err := r.db.
		WithContext(ctx).
		Model(&models.Service{}).
		Where("id = ?", serviceID).
		Select("service_status").
		Take(&status).Error

	if err != nil {
		return "", err
	}

	return status.ServiceStatus, nil
}

func (r *serviceRepository) UpdateServiceSecondaryStatus(ctx context.Context, serviceId uint, serviceStatus models.ServiceSecondaryStatus) error {
	err := r.db.WithContext(ctx).Model(&models.Service{}).
		Where("id = ?", serviceId).
		UpdateColumn("secondary_status", serviceStatus).Error

	return err
}

func (r *serviceRepository) GetServiceSecondaryStatus(
	ctx context.Context,
	serviceID uint,
) (models.ServiceSecondaryStatus, error) {

	var status struct {
		SecondaryStatus models.ServiceSecondaryStatus `gorm:"column:secondary_status"`
	}
	err := r.db.
		WithContext(ctx).
		Model(&models.Service{}).
		Where("id = ?", serviceID).
		Select("secondary_status").
		Take(&status).Error

	if err != nil {
		return "", err
	}

	return status.SecondaryStatus, nil

}

func (r *serviceRepository) IncrementImageTagAndGet(
	ctx context.Context,
	serviceID uint,
) (int, error) {
	var newImageTag int

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Increment atomically
		if err := tx.Model(&models.Service{}).
			Where("id = ?", serviceID).
			UpdateColumn("secondary_status", models.ServiceStatusBuilding).
			UpdateColumn("image_tag", gorm.Expr("image_tag + 1")).
			Error; err != nil {
			return err
		}

		// Read back the updated value
		if err := tx.Model(&models.Service{}).
			Select("image_tag").
			Where("id = ?", serviceID).
			Scan(&newImageTag).
			Error; err != nil {
			return err
		}

		return nil
	})

	return newImageTag, err
}

func (r *serviceRepository) Update(
	ctx context.Context,
	serviceID uint,
	dto dto.UpdateServiceDTO,
) (bool, error) {

	var changed bool

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		updates := map[string]any{
			"name":                dto.Name,
			"git_hub_repository":  dto.GitHubRepository,
			"branch":              dto.Branch,
			"build_cmd":           dto.BuildCmd,
			"run_cmd":             dto.RunCmd,
			"source_provider":     dto.SourceProvider,
			"container_type":      dto.ContainerType,
			"service_port":        dto.ServicePort,
			"instance_request_id": dto.InstanceRequestID,
			"instance_limit_id":   dto.InstanceLimitID,
			"health_end_point":    dto.HealthEndPoint,
			"service_type":        dto.ServiceType,
			"max_connections":     dto.MaxConnections,
		}

		res := tx.
			Model(&models.Service{}).
			Select(
				"name",
				"git_hub_repository",
				"branch",
				"build_cmd",
				"run_cmd",
				"source_provider",
				"container_type",
				"service_port",
				"instance_request_id",
				"instance_limit_id",
				"health_end_point",
				"service_type",
				"max_connections",
				// do NOT include project_id unless intended
			).
			Where("id = ?", serviceID).
			Updates(updates)

		if res.Error != nil {
			return res.Error
		}

		logger.Info("")

		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if res.RowsAffected > 0 {
			changed = true
		}

		// ---- Reconcile source ranges ----
		if dto.SourceRanges != nil {
			sourceChanged, err := r.sourceRangeRepository.ReconcileByServiceID(ctx, tx, serviceID, dto.SourceRanges)
			if err != nil {
				return err
			}

			if sourceChanged {
				changed = true
			}
		}

		// ---- Increment ImageTag if anything changed ----
		if changed {
			if err := tx.
				Model(&models.Service{}).
				Where("id = ?", serviceID).
				UpdateColumn("image_tag", gorm.Expr("image_tag + 1")).
				Error; err != nil {
				return err
			}
		}

		return nil
	})

	return changed, err
}

func (r *serviceRepository) GetImageTag(
	ctx context.Context,
	serviceID uint,
) (int, error) {
	var res struct {
		ImageTag int `gorm:"column:image_tag"`
	}

	err := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Where("id = ?", serviceID).
		Select("image_tag").
		Take(&res).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil // or return a domain-specific error if preferred
		}
		return 0, err
	}

	return res.ImageTag, nil
}

func (r *serviceRepository) GetNamespaceById(ctx context.Context, serviceId uint) (string, error) {

	var res struct {
		Namespace string `gorm:"column:namespace"`
	}

	err := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Where("id = ?", serviceId).
		Select("namespace").
		Take(&res).Error

	if err != nil {
		return res.Namespace, err
	}

	return res.Namespace, nil

}

func (r *serviceRepository) DeleteByID(id uint) error {
	if id == 0 {
		return errors.New("invalid service id")
	}

	result := r.db.
		Where("id = ?", id).
		Delete(&models.Service{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *serviceRepository) UpdateCommit(
	ctx context.Context,
	serviceID uint,
	commit string,
) error {

	result := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Where("id = ?", serviceID).
		Update("commit", commit)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *serviceRepository) GetCommit(
	ctx context.Context,
	serviceId uint,
) (string, error) {

	var res struct {
		Commit string `gorm:"column:commit"`
	}

	err := r.db.WithContext(ctx).Model(&models.Service{}).Where("id = ?", serviceId).Select("commit").Take(&res).Error

	return res.Commit, err

}

// GetCmIdByServiceID returns the CmId for a given serviceId
func (r *serviceRepository) GetCmIdByServiceID(ctx context.Context, serviceId uint) (string, error) {
	var res struct {
		CmId string `gorm:"column:cm_id"`
	}
	err := r.db.WithContext(ctx).
		Model(&models.Service{}).
		Where("id = ?", serviceId).
		Select("cm_id").
		Take(&res).Error
	if err != nil {
		return "", err
	}
	return res.CmId, nil
}
