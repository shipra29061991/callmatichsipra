package routes

import (
	"cm-api/aws"
	"cm-api/dto"
	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"cm-api/utils"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	v1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ServiceHandler struct {
	db                   *gorm.DB
	repo                 repository.ServiceRepository
	serviceSettingsRepo  repository.ServiceSettingsRepository
	projectRepo          *repository.ProjectRepository
	accessRepo           *repository.CompanyUserRepository
	envRepo              *repository.EnvironmentRepository
	envMappingRepo       *repository.EnvironmentMappingRepository
	envVarRepo           *repository.EnvironmentVariableRepository
	privateKeyConfigRepo *repository.PrivateKeyConfigRepository
	sourceRangeRepo      repository.SourceRangeRepository
	serviceEventRepo     repository.ServiceStatusEventRepository
	builderJobRepo       *repository.JobTokenRepository
}

type serviceCreationScope struct {
	serviceType models.ServiceType
	isPublic    bool
}

func (s *ServiceHandler) resolveNamespace(c *gin.Context, projectID *string) (string, error) {
	if projectID != nil {
		projectId, err := strconv.Atoi(*projectID)
		if err != nil {
			return "", err
		}

		project, err := s.projectRepo.FindByID(uint(projectId))
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("%s-%d", utils.SanitizeK8sName(strings.ToLower(project.Name)), project.ID), nil
	}

	return fmt.Sprintf("%s-%d", "global", c.GetUint("userId")), nil
}

func NewServiceHandler(db *gorm.DB) *ServiceHandler {
	return &ServiceHandler{
		db:                   db,
		repo:                 repository.NewServiceRepository(db),
		serviceSettingsRepo:  repository.NewServiceSettingsRepository(db),
		projectRepo:          repository.NewProjectRepository(db),
		accessRepo:           repository.NewCompanyUserRepository(db),
		envRepo:              repository.NewEnvironmentRepository(db),
		envVarRepo:           repository.NewEnvironmentVariableRepository(db),
		envMappingRepo:       repository.NewEnvironmentMappingRepository(db),
		privateKeyConfigRepo: repository.NewPrivateKeyConfigRepository(db),
		sourceRangeRepo:      repository.NewSourceRangeRepository(db),
		serviceEventRepo:     repository.NewServiceStatusEventRepository(db),
		builderJobRepo:       repository.NewJobTokenRepository(db),
	}
}

func (s *ServiceHandler) requireProjectPermission(c *gin.Context, projectID *string, required models.ProjectPermission) bool {
	if projectID == nil || *projectID == "" {
		return true
	}

	id, err := strconv.Atoi(*projectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return false
	}

	allowed, err := s.accessRepo.HasPermission(c.GetUint("userId"), uint(id), required)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return false
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return false
	}

	return true
}

func (s *ServiceHandler) requireServicePermission(c *gin.Context, service *models.Service, required models.ProjectPermission) bool {
	if service.ProjectID == nil {
		if service.UserID != c.GetUint("userId") {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient service permission"})
			return false
		}
		return true
	}

	allowed, err := s.accessRepo.HasPermission(c.GetUint("userId"), *service.ProjectID, required)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return false
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return false
	}

	return true
}

func (s *ServiceHandler) createWithScope(c *gin.Context, scope serviceCreationScope) {
	var req dto.CreateServiceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.ServiceType != scope.serviceType {
		req.ServiceType = scope.serviceType
	}
	if req.ServiceType == models.CronJob && req.CronSchedule == "" {
		req.CronSchedule = "0 * * * *"
	}

	if !s.requireProjectPermission(c, req.ProjectID, models.ProjectPermissionCreate) {
		return
	}

	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	namespace, err := s.resolveNamespace(c, req.ProjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.repo.CheckUnique(req.Name, namespace); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var service *models.Service
	cmServiceId := utils.GenerateUniqueString()

	err = s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		logger.Info("Resolving source provider", "providerId", req.GitCreds)

		sourceProviderID, err := strconv.Atoi(req.GitCreds)
		if err != nil {
			return err
		}

		if _, err := kube.ResolveGitSource(c, tx, c.GetUint("userId"), uint(sourceProviderID), req.GitRepo); err != nil {
			return err
		}

		if req.ContainerType == "docker" && req.DockerFile == "" {
			return errors.New("dockerfile not defined")
		}

		service = &models.Service{
			UserID:            c.GetUint("userId"),
			Name:              req.Name,
			Namespace:         namespace,
			GitHubRepository:  req.GitRepo,
			Branch:            req.GitBranch,
			ContainerType:     models.ContainerType(req.ContainerType),
			InstanceRequestID: req.InstanceRequestsID,
			InstanceLimitID:   req.InstanceLimitsID,
			IsPublic:          scope.isPublic,
			ServiceType:       scope.serviceType,
			BuildCmd:          req.BuildCmd,
			RunCmd:            req.RunCmd,
			ServicePort:       req.ServicePort,
			ImageTag:          0,
			MinReplicas:       1,
			HealthEndPoint:    req.HealthEndPoint,
			CronSchedule:      req.CronSchedule,
			SourceProvider:    uint(sourceProviderID),
			CmId:              cmServiceId,
			DockerFilePath:    req.DockerFile,
		}

		if req.ProjectID != nil {
			projectId, err := strconv.Atoi(*req.ProjectID)
			if err != nil {
				return err
			}
			service.ProjectID = kube.Ptr(uint(projectId))
		}

		serviceRepo := repository.NewServiceRepository(tx)
		if err := serviceRepo.Create(service); err != nil {
			return err
		}

		serviceSettingsRepo := repository.NewServiceSettingsRepository(tx)
		if err := serviceSettingsRepo.Upsert(c, &models.ServiceSettings{
			ServiceID:     service.ID,
			AutoScaling:   true,
			AutoDeploy:    true,
			PRPreviews:    false,
			Notifications: true,
		}); err != nil {
			return err
		}

		var sourceRanges []models.SourceRange
		for _, sourceRange := range req.SourceRanges {
			sourceRanges = append(sourceRanges, models.SourceRange{
				ServiceID: service.ID,
				Range:     sourceRange,
			})
		}

		sourceRangeRepo := repository.NewSourceRangeRepository(tx)
		if err := sourceRangeRepo.BulkCreate(c, sourceRanges); err != nil {
			return err
		}

		buildjobname := fmt.Sprintf("%s-%s", req.Name, namespace)
		prefix := utils.Random6Digit()
		envName := fmt.Sprintf("%s-%d", buildjobname, prefix)
		env := models.Environment{Name: envName, UserID: c.GetUint("userId")}
		envRepo := repository.NewEnvironmentRepository(tx)
		if err := envRepo.Create(c, &env); err != nil {
			return err
		}

		var variables []models.EnvironmentVariable
		for _, v := range req.Variables {
			variables = append(variables, models.EnvironmentVariable{
				EnvironmentID: env.ID,
				Key:           v.Key,
				Value:         v.Value,
				IsSecret:      v.IsSecret,
			})
		}

		envVarRepo := repository.NewEnvironmentVariableRepository(tx)
		if err := envVarRepo.CreateBulk(c, variables); err != nil {
			return err
		}

		envVarMapping := models.EnvironmentMapping{
			EnvironmentID: env.ID,
			Scope:         models.MappingScopeService,
			ProjectID:     nil,
			ServiceID:     &service.ID,
		}

		if err := envVarMapping.Validate(); err != nil {
			return err
		}

		envMappingRepo := repository.NewEnvironmentMappingRepository(tx)
		if err := envMappingRepo.Create(c, &envVarMapping); err != nil {
			return err
		}

		if len(req.Secrets) > 0 {
			for _, secret := range req.Secrets {
				labels := map[string]string{
					"secret-type":              "fileobj",
					kube.ServiceIdLabel:        cmServiceId,
					kube.CmSecretFilenameLabel: utils.AddPrefixS(secret.Filename),
				}
				data := make(map[string]string)
				data[secret.Filename] = secret.Content
				if err := kubeClient.CreateSecret(c, service.Namespace, utils.SanitizeK8sName(fmt.Sprintf("mountsecrets%s", secret.Filename)), data, labels); err != nil {
					return err
				}
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := reconcileGitLabWebhookTransition(c, s.db, nil, false, service, true); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := reconcileBitbucketWebhookTransition(c, s.db, nil, false, service, true); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	version, err := kubeClient.DeployCommit(c, service.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"serviceId": service.ID, "version": version})
}

func (s *ServiceHandler) Create(c *gin.Context) {
	s.createWithScope(c, serviceCreationScope{serviceType: models.WebService, isPublic: true})
}

func (s *ServiceHandler) CreatePrivate(c *gin.Context) {
	s.createWithScope(c, serviceCreationScope{serviceType: models.PrivateService, isPublic: false})
}

func (s *ServiceHandler) CreateCronJob(c *gin.Context) {
	s.createWithScope(c, serviceCreationScope{serviceType: models.CronJob, isPublic: false})
}

func (s *ServiceHandler) CreateBackgroundWorker(c *gin.Context) {
	s.createWithScope(c, serviceCreationScope{serviceType: models.Job, isPublic: false})
}

func (s *ServiceHandler) CreateRedis(c *gin.Context) {
	var req dto.CreateRedisServiceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ServiceType = models.RedisService

	if !s.requireProjectPermission(c, req.ProjectID, models.ProjectPermissionCreate) {
		return
	}

	namespace, err := s.resolveNamespace(c, req.ProjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.repo.CheckUnique(req.Name, namespace); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	instanceTypeRepo := repository.NewInstanceTypeRepository(s.db)
	instanceLimit, err := instanceTypeRepo.FindByID(c, req.InstanceLimitsID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if instanceLimit == nil || !kube.IsRedisCompatibleInstance(*instanceLimit) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid redis instance type"})
		return
	}

	instanceRequest, err := instanceTypeRepo.FindByID(c, req.InstanceRequestsID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if instanceRequest == nil || !kube.IsRedisCompatibleInstance(*instanceRequest) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid redis instance type"})
		return
	}

	cmServiceID := utils.GenerateUniqueString()
	service := &models.Service{
		UserID:            c.GetUint("userId"),
		Name:              req.Name,
		Namespace:         namespace,
		GitHubRepository:  "redis",
		Branch:            "main",
		ContainerType:     models.ContainerTypeDocker,
		InstanceRequestID: req.InstanceRequestsID,
		InstanceLimitID:   req.InstanceLimitsID,
		IsPublic:          false,
		ServiceType:       models.RedisService,
		RunCmd:            "redis-server",
		ServicePort:       kube.RedisPort,
		ImageTag:          0,
		ActiveTag:         0,
		MinReplicas:       1,
		SourceProvider:    0,
		CmId:              cmServiceID,
		MaxConnections:    kube.RedisMaxConnectionsForInstance(instanceLimit),
	}

	if req.ProjectID != nil {
		projectId, err := strconv.Atoi(*req.ProjectID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		service.ProjectID = kube.Ptr(uint(projectId))
	}

	if err := s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		serviceRepo := repository.NewServiceRepository(tx)
		if err := serviceRepo.Create(service); err != nil {
			return err
		}

		serviceSettingsRepo := repository.NewServiceSettingsRepository(tx)
		return serviceSettingsRepo.Upsert(c, &models.ServiceSettings{
			ServiceID:     service.ID,
			AutoScaling:   false,
			AutoDeploy:    false,
			PRPreviews:    false,
			Notifications: true,
		})
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	version, err := kubeClient.DeployCommit(c, service.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"serviceId":      service.ID,
		"version":        version,
		"maxConnections": service.MaxConnections,
	})
}

func (s *ServiceHandler) List(c *gin.Context) {
	projectIDStr := c.Query("projectId")

	var projectID *uint
	var userID *uint
	if projectIDStr != "" {
		parsed, err := strconv.Atoi(projectIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid projectId"})
			return
		}
		if !s.requireProjectPermission(c, &projectIDStr, models.ProjectPermissionView) {
			return
		}
		projectID = kube.Ptr(uint(parsed))
	} else {
		userID = kube.Ptr(c.GetUint("userId"))
	}

	services, err := s.repo.List(c, projectID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.ServiceListItemDTO, 0, len(services))
	for _, svc := range services {
		resp = append(resp, dto.ServiceListItemDTO{
			ID:            svc.ID,
			Name:          svc.Name,
			Status:        string(svc.ServiceStatus),
			ContainerType: string(svc.ContainerType),
			RequestCpu:    svc.InstanceRequest.CPU,
			RequestMemory: svc.InstanceRequest.RAM,
			LimitCpu:      svc.InstanceLimit.CPU,
			LimitMemory:   svc.InstanceLimit.RAM,
			Updated:       utils.DiffFromNowLargestUnit(svc.UpdatedAt),
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (s *ServiceHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service id"})
		return
	}

	service, err := s.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionView) {
		return
	}

	resp := dto.ServiceGetResponseDTO{
		ID:              service.ID,
		Name:            service.Name,
		Repo:            service.GitHubRepository,
		Branch:          service.Branch,
		Type:            string(service.ServiceType),
		IsPublic:        fmt.Sprintf("%t", service.IsPublic),
		DeploymentName:  fmt.Sprintf("%s", service.CmId),
		ContainerType:   string(service.ContainerType),
		LimitCpu:        service.InstanceLimit.CPU,
		LimitMemory:     service.InstanceLimit.RAM,
		RequestCpu:      service.InstanceRequest.CPU,
		RequestMemory:   service.InstanceRequest.RAM,
		MaxConnections:  service.MaxConnections,
		Version:         service.ImageTag,
		ServiceStatus:   string(service.ServiceStatus),
		SecondaryStatus: string(service.SecondaryStatus),
	}

	resp.PublicURL = service.PublicUrl

	if service.PrivateUrl == "" {
		resp.PrivateURL = fmt.Sprintf("%s.%s.svc", service.CmId, service.Namespace)
	} else {
		resp.PrivateURL = service.PrivateUrl
	}

	c.JSON(http.StatusOK, resp)
}

func (s *ServiceHandler) DeployLatestCommit(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	service, err := s.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionDeploy) {
		return
	}

	version, err := kubeClient.DeployCommit(c, uint(id))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "version": version})

}

func (s *ServiceHandler) GetServiceSettings(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service id"})
		return
	}

	service, err := s.repo.GetByID(uint(id))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionView) {
		return
	}

	sourceRangesObjects, err := s.sourceRangeRepo.GetByServiceID(c, service.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	sourceRanges := []string{}

	for _, sourceRange := range sourceRangesObjects {
		sourceRanges = append(sourceRanges, sourceRange.Range)
	}

	serviceSettings, err := s.serviceSettingsRepo.EnsureDefaults(c, service.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	settingResp := dto.ServiceSettingsDTO{
		Name:             service.Name,
		GitCreds:         service.SourceProvider,
		GitRepo:          service.GitHubRepository,
		GitBranch:        service.Branch,
		BuildCmd:         service.BuildCmd,
		RunCmd:           service.RunCmd,
		ServiceType:      service.ServiceType,
		ContainerType:    string(service.ContainerType),
		InstanceRequests: service.InstanceRequestID,
		InstanceLimits:   service.InstanceLimitID,
		ServicePort:      service.ServicePort,
		Health:           service.HealthEndPoint,
		SourceRanges:     sourceRanges,
		DockerFile:       service.DockerFilePath,
		MaxConnections:   service.MaxConnections,
		AutoScaling:      serviceSettings.AutoScaling,
		AutoDeploy:       serviceSettings.AutoDeploy,
		PRPreviews:       serviceSettings.PRPreviews,
		Notifications:    serviceSettings.Notifications,
	}

	c.JSON(http.StatusOK, settingResp)

}

func (s *ServiceHandler) GetServiceEnvs(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service id"})
		return
	}

	service, err := s.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionView) {
		return
	}

	envmapping, err := s.envMappingRepo.GetDefaultByService(c, uint(id))

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, dto.ServiceEnvironmentResponse{
				Id:        0,
				Variables: []dto.UpdateEnvVarRequest{},
				Secrets:   []dto.Secret{},
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service id"})
		return
	}

	environment, err := s.envRepo.GetByID(c, envmapping.EnvironmentID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var variables = []dto.UpdateEnvVarRequest{}

	for _, evar := range environment.Variables {

		variables = append(variables, dto.UpdateEnvVarRequest{
			Key:      evar.Key,
			Value:    evar.Value,
			IsSecret: evar.IsSecret,
			ID:       evar.ID,
		})

	}

	kubeClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	secrets, err := GetSecretInt(c, c.Param("id"), kubeClient, s.repo)

	resp := dto.ServiceEnvironmentResponse{
		Id:        environment.ID,
		Variables: variables,
		Secrets:   secrets,
	}

	c.JSON(http.StatusOK, resp)
}

func (s *ServiceHandler) UpdateServiceEnvironment(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service, err := s.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionDeploy) {
		return
	}

	var req dto.ServiceEnvironmentUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		envVarRepo := repository.NewEnvironmentVariableRepository(tx)
		// Replace variables
		if err := envVarRepo.DeleteByEnvironmentID(c, req.Id); err != nil {
			return err
		}

		var vars []models.EnvironmentVariable
		for _, v := range req.Variables {
			vars = append(vars, models.EnvironmentVariable{
				EnvironmentID: req.Id,
				Key:           v.Key,
				Value:         v.Value,
				IsSecret:      v.IsSecret,
			})
		}

		err = envVarRepo.CreateBulk(c, vars)
		if err != nil {
			return err
		}

		for _, secret := range req.Secrets {
			labels := map[string]string{
				"secret-type":              "fileobj",
				kube.ServiceIdLabel:        service.CmId,
				kube.CmSecretFilenameLabel: utils.AddPrefixS(secret.Filename),
			}
			data := make(map[string]string)
			data[secret.Filename] = secret.Content
			err = kubeClient.CreateOrUpdateSecret(c, service.Namespace, utils.SanitizeK8sName(fmt.Sprintf("mountsecrets%s", secret.Filename)), data, labels)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	version, err := kubeClient.DeployCommit(c, uint(id))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "version": version})
}

func (s *ServiceHandler) UpdateServiceSettings(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deploy, err := strconv.ParseBool(c.Query("deploy"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req dto.UpdateServiceDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	beforeService, err := s.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if !s.requireServicePermission(c, beforeService, models.ProjectPermissionCreate) {
		return
	}

	beforeSettings, err := s.serviceSettingsRepo.EnsureDefaults(c, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if req.ServiceType == models.RedisService {
		instanceTypeRepo := repository.NewInstanceTypeRepository(s.db)
		instanceLimit, err := instanceTypeRepo.FindByID(c, req.InstanceLimitID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if instanceLimit == nil || !kube.IsRedisCompatibleInstance(*instanceLimit) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid redis instance type"})
			return
		}
		req.MaxConnections = kube.RedisMaxConnectionsForInstance(instanceLimit)
		req.ServicePort = kube.RedisPort
		req.ContainerType = models.ContainerTypeDocker
		req.RunCmd = "redis-server"
		req.BuildCmd = ""
		req.GitHubRepository = beforeService.GitHubRepository
		req.Branch = beforeService.Branch
		req.SourceProvider = beforeService.SourceProvider
		req.HealthEndPoint = beforeService.HealthEndPoint
	}

	_, err = s.repo.Update(c, uint(id), req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = s.serviceSettingsRepo.Upsert(c, &models.ServiceSettings{
		ServiceID:     uint(id),
		AutoScaling:   req.AutoScaling,
		AutoDeploy:    req.AutoDeploy,
		PRPreviews:    req.PRPreviews,
		Notifications: req.Notifications,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	afterService, err := s.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := reconcileGitLabWebhookTransition(c, s.db, beforeService, beforeSettings.AutoDeploy, afterService, req.AutoDeploy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := reconcileBitbucketWebhookTransition(c, s.db, beforeService, beforeSettings.AutoDeploy, afterService, req.AutoDeploy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if deploy {
		if !s.requireServicePermission(c, beforeService, models.ProjectPermissionDeploy) {
			return
		}
		kubeClient, err := kube.GetKubeClient(c)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		version, err := kubeClient.DeployCommit(c, uint(id))

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"ok": true, "version": version})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})

}

func (s *ServiceHandler) DeleteService(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ecrClient := aws.GetECR(c)

	service, err := s.repo.GetByID(uint(id))

	if err != nil {
		logger.Error("Error fetching service", "serviceId", id, "error", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionDeploy) {
		return
	}

	serviceSettings, err := s.serviceSettingsRepo.EnsureDefaults(c, service.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := reconcileGitLabWebhookTransition(c, s.db, service, serviceSettings.AutoDeploy, nil, false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := reconcileBitbucketWebhookTransition(c, s.db, service, serviceSettings.AutoDeploy, nil, false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = cmClient.DeleteServiceResources(c, service)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if service.ServiceType != models.RedisService {
		err = ecrClient.DeleteRepository(c, service.CmId, true)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	err = s.repo.DeleteByID(uint(id))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})

}

func (s *ServiceHandler) PauseService(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service, err := s.repo.GetByID(uint(id))

	if err != nil {
		logger.Error("Error fetching service", "serviceId", id, "error", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionDeploy) {
		return
	}

	err = cmClient.SuspendService(c, service)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "serviceStatus": models.ServiceStatusSuspended})

}

func (s *ServiceHandler) UnpauseService(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	service, err := s.repo.GetByID(uint(id))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireServicePermission(c, service, models.ProjectPermissionDeploy) {
		return
	}

	err = kubeClient.ResumeService(c, service)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "serviceStatus": models.ServiceStatusRunning})

}

func (s *ServiceHandler) UpdateServiceCommit(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	commit := c.Param("commit")

	token := c.Param("token")

	jobID := c.Param("jobId")

	_, err = s.builderJobRepo.ValidateForJob(token, jobID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = s.repo.UpdateCommit(c, uint(id), commit)

}

func getRequiredLabels(labels map[string]string) map[string]string {

	return map[string]string{
		kube.CmCommitLabel: labels[kube.CmCommitLabel],
		kube.CmPodLogLabel: labels[kube.CmPodLogLabel],
	}

}

// GetServiceReplicaSets fetches paginated ReplicaSets for a service, checks against Kubernetes, and marks missing ones as inactive
func (s *ServiceHandler) GetServiceReplicaSets(c *gin.Context) {
	serviceIDStr := c.Param("id")
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	serviceID, err := strconv.Atoi(serviceIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service id"})
		return
	}
	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	// Get service for namespace and deployment info
	svc, err := s.repo.GetByID(uint(serviceID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}
	if !s.requireServicePermission(c, svc, models.ProjectPermissionView) {
		return
	}

	offset := (page - 1) * pageSize
	db := repository.NewReplicaSetRepository(s.db)
	var dbSets []models.ReplicaSet
	if err := s.db.WithContext(c).
		Where("service_id = ?", serviceID).
		Order("version DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&dbSets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get all ReplicaSets from Kubernetes for this deployment
	// add deployment labels

	rsList, err := kubeClient.KubeClient.AppsV1().ReplicaSets(svc.Namespace).List(c, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("%s=deployment-%s", kube.DeploymentNameLabel, svc.CmId),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	kubeSet := make(map[string]v1.ReplicaSet)
	for _, rs := range rsList.Items {
		// UniqueID: deploymentID-imageTag
		tag := rs.Labels["app.kubernetes.io/cm-log"]
		uniqueID := fmt.Sprintf("%s", tag)
		kubeSet[uniqueID] = rs
	}

	var depRevision []dto.DeploymentRevisionDTO
	// Mark DB ReplicaSets not found in Kubernetes as inactive
	for _, dbSet := range dbSets {

		_, found := kubeSet[dbSet.UniqueID]

		if !found && dbSet.Status != models.VersionFailed && dbSet.Status == models.VerionRollback {

			_ = db.UpdateReplicaSetStatus(c, dbSet.UniqueID, models.VersionInactive)

		}

		entry := dto.DeploymentRevisionDTO{
			IsLive:     dbSet.Status,
			Version:    dbSet.UniqueID,
			Labels:     dbSet.Labels,
			UpdateTime: dbSet.UpdatedAt,
		}
		parts := strings.Split(dbSet.UniqueID, "-")
		pods, err := kubeClient.GetPodsForReplicaSet(c, svc.Namespace, parts[1], svc.CmId)

		if err == nil && len(pods) > 0 {
			entry.Pods = pods
		}

		depRevision = append(depRevision, entry)

	}

	// slices.Reverse(depRevision)

	c.JSON(http.StatusOK, depRevision)
}

// func (s *ServiceHandler) GetServiceReplicaSets(c *gin.Context) {

// 	ctx := c.Request.Context()

// 	serviceId, err := strconv.Atoi(c.Param("id"))

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	service, err := s.repo.GetByID(uint(serviceId))

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	cmClient, err := kube.GetKubeClient(c)

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	deploymentName := fmt.Sprintf("deployment-%s", service.CmId)

// 	revisions, err := cmClient.GetDeploymentReplicaSetRevisions(
// 		ctx,
// 		service.Namespace,
// 		deploymentName,
// 	)

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// deploy, err := cmClient.KubeClient.AppsV1().
// 	// 	Deployments(service.Namespace).
// 	// 	Get(ctx, deploymentName, metav1.GetOptions{})
// 	// if err != nil {
// 	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 	// 	return
// 	// }

// 	// liveRevStr := deploy.Annotations["deployment.kubernetes.io/revision"]
// 	// liveRev, _ := strconv.ParseInt(liveRevStr, 10, 64)

// 	// Fetch all ReplicaSets once
// 	// rsList, err := cmClient.KubeClient.AppsV1().
// 	// 	ReplicaSets(service.Namespace).
// 	// 	List(ctx, metav1.ListOptions{})
// 	// if err != nil {
// 	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 	// 	return
// 	// }

// 	var depRevision []dto.DeploymentRevisionDTO

// 	for _, rev := range revisions {

// 		isLive, _, _ := kube.GetReplicaSetStatus(rev.DisplayRevision, service)

// 		entry := dto.DeploymentRevisionDTO{
// 			Version:    rev.DisplayRevision,
// 			IsLive:     isLive,
// 			Labels:     getRequiredLabels(rev.Labels),
// 			UpdateTime: rev.UpdateAt,
// 		}

// 		// Attach pods ONLY if failed
// 		pods, err := cmClient.GetPodsForReplicaSet(
// 			ctx,
// 			service.Namespace,
// 			rev.UID,
// 		)
// 		if err == nil && len(pods) > 0 {
// 			entry.Pods = pods
// 		}

// 		depRevision = append(depRevision, entry)
// 	}

// 	slices.Reverse(depRevision)
// 	c.JSON(http.StatusOK, depRevision)

// }

func RegisterServiceRoutes(r *gin.RouterGroup, bg *gin.RouterGroup, db *gorm.DB) {
	handler := NewServiceHandler(db)
	bg.GET("/services/update", handler.UpdateServiceCommit)
	services := r.Group("/services")
	{
		services.GET("/", handler.List)
		services.POST("/", handler.Create)
		services.POST("/web", handler.Create)
		services.POST("/private", handler.CreatePrivate)
		services.POST("/cronjob", handler.CreateCronJob)
		services.POST("/worker", handler.CreateBackgroundWorker)
		services.POST("/redis", handler.CreateRedis)
		services.GET("/:id", handler.Get)
		services.DELETE("/:id", handler.DeleteService)
		services.POST("/pause/:id", handler.PauseService)
		services.POST("/unpause/:id", handler.UnpauseService)
		services.POST("/suspend/:id", handler.PauseService)
		services.POST("/resume/:id", handler.UnpauseService)
		services.GET("/rs/:id", handler.GetServiceReplicaSets)
		services.GET("/settings/:id", handler.GetServiceSettings)
		services.PUT("/settings/:id/", handler.UpdateServiceSettings)
		services.GET("/deploy/:id", handler.DeployLatestCommit)
		services.GET("/envs/:id", handler.GetServiceEnvs)
		services.PUT("/envs/:id", handler.UpdateServiceEnvironment)
	}

}
