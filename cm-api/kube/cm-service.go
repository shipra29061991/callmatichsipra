package kube

import (
	"cm-api/dto"
	"cm-api/models"
	"cm-api/utils"
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) DeploySvcEnvMap(ctx context.Context, service *models.Service, namespace string) error {

	deploymentName := service.CmId

	cmInputsLabel := dto.CmLabelsInput{

		Chart:            fmt.Sprintf("cm-builder-%d", service.ImageTag),
		AppName:          fmt.Sprintf("deployment-%s", deploymentName),
		Instance:         fmt.Sprintf("deployment-%s", deploymentName),
		Version:          fmt.Sprintf("v-%d", service.ImageTag),
		ManagedBy:        CmManagebyValue,
		ServiceId:        fmt.Sprintf("%d", service.ID),
		PodLogLabel:      fmt.Sprintf("%s-%d", service.CmId, service.ImageTag),
		Commit:           fmt.Sprintf("%s", service.Commit),
		BuildVersionTag:  fmt.Sprintf("%d", service.ImageTag),
		NamespaceLabel:   namespace,
		ServiceNameLabel: service.Name,
	}

	labels := BuildCmLabels(cmInputsLabel)

	envMappings, err := c.EnvVarMappingRepo.GetByService(ctx, service.ID)

	logger.Info("Got attached environments for the service", "number", len(envMappings))

	if err != nil {
		logger.Error("Error getting env mappings", "serviceid", service.ID, "error", err.Error())
		return err
	}

	envVars := []models.EnvironmentVariable{}

	for _, envMapping := range envMappings {

		envVarSlice, err := c.EnvVarRepo.GetByEnvironmentID(ctx, uint(envMapping.EnvironmentID))
		if err != nil {
			logger.Error("Error getting env", "envid", envMapping.EnvironmentID, "error", err.Error())
			return err
		}
		envVars = append(envVars, envVarSlice...)
	}

	logger.Info("Total env vars to be created", "length", len(envVars))

	_, _, err = c.CreateOrUpdateServiceEnvFile(
		ctx,
		namespace,
		deploymentName,
		envVars,
		labels,
	)

	if err != nil {
		logger.Error("Error creating service envs", "error", err.Error())
		return err
	}

	return nil
}

func (c *CmClient) DeployCmDeployment(ctx context.Context, serviceIdStr string, triggeredBy string) error {

	logger = utils.GetLogger(nil, utils.GetLogOptions())

	serviceId, _ := strconv.Atoi(serviceIdStr)
	service, err := c.ServiceRepo.GetByID(uint(serviceId))
	deploymentName := service.CmId

	logger.Info("Starting deployment for service", "id", serviceId)

	if err != nil {
		logger.Error("Error fetching service", "serviceId", serviceId, "error", err.Error())

		return err
	}

	// ensure the namespace exists

	err = c.EnsureNamespaceExists(ctx, service.Namespace)

	if err != nil {

		logger.Error("Error creating namespace", "namespace", service.Namespace, "error", err.Error())
		return err
	}

	logger.Info("Ensured ", "namespace", service.Namespace)

	var namespaceLabel string

	if service.ProjectID == nil {
		namespaceLabel = "global"
	} else {
		project, err := c.ProjectRepo.FindByID(*service.ProjectID)
		if err != nil {
			logger.Error("Error finding the service project", "id", serviceId)

		} else {
			namespaceLabel = project.Name
		}

	}

	cmInputsLabel := dto.CmLabelsInput{

		Chart:            fmt.Sprintf("cm-builder-%d", service.ImageTag),
		AppName:          fmt.Sprintf("deployment-%s", deploymentName),
		Instance:         fmt.Sprintf("deployment-%s", deploymentName),
		Version:          fmt.Sprintf("v-%d", service.ImageTag),
		ManagedBy:        CmManagebyValue,
		ServiceId:        fmt.Sprintf("%d", service.ID),
		TriggeredBy:      triggeredBy,
		PodLogLabel:      fmt.Sprintf("%s-%d", service.CmId, service.ImageTag),
		Commit:           fmt.Sprintf("%s", service.Commit),
		BuildVersionTag:  fmt.Sprintf("%d", service.ImageTag),
		NamespaceLabel:   namespaceLabel,
		ServiceNameLabel: service.Name,
		ClientId:         fmt.Sprintf("%d", service.UserID),
	}

	labels := BuildCmLabels(cmInputsLabel)

	cmSelectorLabelsInput := dto.CmSelectorLabelsInput{
		AppName:  fmt.Sprintf("deployment-%s", deploymentName),
		Instance: fmt.Sprintf("deployment-%s", deploymentName),
	}

	selectorLabels := BuildCmSelectorLabels(cmSelectorLabelsInput)

	envMappings, err := c.EnvVarMappingRepo.GetByService(ctx, uint(serviceId))

	logger.Info("Got attached environments for the service", "number", len(envMappings))

	if err != nil {
		logger.Error("Error getting env mappings", "serviceid", serviceId, "error", err.Error())
		return err
	}

	envVars := []models.EnvironmentVariable{}

	for _, envMapping := range envMappings {

		envVarSlice, err := c.EnvVarRepo.GetByEnvironmentID(ctx, uint(envMapping.EnvironmentID))
		if err != nil {
			logger.Error("Error getting env", "envid", envMapping.EnvironmentID, "error", err.Error())
			return err
		}
		envVars = append(envVars, envVarSlice...)
	}

	logger.Info("Total env vars to be created", "length", len(envVars))

	envMap, changed, err := c.CreateOrUpdateServiceEnvMap(
		ctx,
		service.Namespace,
		deploymentName,
		envVars,
		labels,
	)

	if err != nil {
		logger.Error("Error creating service envs", "error", err.Error())
		return err
	}

	logger.Debug("Envs are changed ", "status", changed)
	// create image pull secret
	ecrCreds, err := c.ECRClient.GetAuth(ctx)

	if err != nil {
		logger.Error("Error getting ecr creds", "error", err.Error())
		return err
	}

	imagePullRequest := dto.ImagePullSecretRequest{
		Name:      ImagePullSecretName,
		Namespace: service.Namespace,
		Username:  ecrCreds.Username,
		Password:  ecrCreds.Password,
		Registry:  ecrCreds.Registry,
	}

	err = c.CreateOrUpdateImagePullSecret(ctx, imagePullRequest)

	if err != nil {
		logger.Error("Error creating image pull secrets", "error", err.Error())
		return err
	}

	autoMountServiceAccountToken := true

	serviceAccountDto := dto.ServiceAccountDTO{
		Name:                         deploymentName,
		Namespace:                    service.Namespace,
		Labels:                       labels,
		AutomountServiceAccountToken: &autoMountServiceAccountToken,
	}

	instanceLimits, err := c.InstanceTypeRepo.FindByID(ctx, service.InstanceLimitID)
	if err != nil {
		logger.Error("Error getting instance limits", "instanceid", service.InstanceLimitID, "error", err.Error())
		return err
	}
	instanceRequests, err := c.InstanceTypeRepo.FindByID(ctx, service.InstanceRequestID)

	if err != nil {
		logger.Error("Error getting instance requests", "instanceid", service.InstanceRequestID, "error", err.Error())
		return err
	}

	logger.Info("resource for the deployment", "instanceLimits", instanceLimits, "instanceRequests", instanceRequests)

	resourceValues := dto.ResourceValues{
		Requests: dto.ResourceSpec{
			CPU:    instanceRequests.CPU,
			Memory: instanceRequests.RAM,
		},
		Limits: dto.ResourceSpec{
			CPU:    instanceLimits.CPU,
			Memory: instanceLimits.RAM,
		},
	}

	servicePort := service.ServicePort

	logger.Info("service running at port", "port", servicePort)

	if err != nil {
		logger.Error("Service port not valid", "serviceport", servicePort, "error", err.Error())
		return err
	}

	logger.Info("service health check at", "path", service.HealthEndPoint)

	httpProbe := dto.HTTPProbe{
		Path: service.HealthEndPoint,
		Port: int32(servicePort),
	}

	serviceImage := fmt.Sprintf("%s/%s:%s-%d", ecrCreds.Registry, deploymentName, deploymentName, service.ImageTag)

	logger.Info("service image", "image", serviceImage)

	annotations := BuildAnnotation(envMap.ResourceVersion, fmt.Sprintf("%s-%s-%d", service.Name, service.Namespace, service.ImageTag))

	// get source ranges for the service
	sourceRanges, err := c.SourceRangeRepo.GetByServiceID(ctx, service.ID)

	if err != nil {
		logger.Error("Error getting source ranges for", "service", service.ID, "error", err.Error())
		return err
	}

	stringSourceRanges := []string{}

	for _, sourceRange := range sourceRanges {
		stringSourceRanges = append(stringSourceRanges, sourceRange.Range)
	}

	logger.Info("Service firewal open from", "sourceranges", stringSourceRanges)

	var serviceValues dto.ServiceParams

	if service.ServiceType == models.PrivateService {

		serviceValues = dto.ServiceParams{
			Name:         fmt.Sprintf("deployment-%s", deploymentName),
			Namespace:    service.Namespace,
			Labels:       labels,
			Selector:     selectorLabels,
			Subnets:      Ptr(ClusterSubnets),
			SourceRanges: stringSourceRanges,
			Type:         "ClusterIP",
			Port:         80,
			TargetPort:   int32(servicePort),
		}

	}

	if service.ServiceType == models.WebService {

		serviceValues = dto.ServiceParams{
			Name:         fmt.Sprintf("deployment-%s", deploymentName),
			Namespace:    service.Namespace,
			Labels:       labels,
			Selector:     selectorLabels,
			Subnets:      Ptr(ClusterSubnets),
			SourceRanges: stringSourceRanges,
			Type:         "ClusterIP",
			Port:         80,
			TargetPort:   int32(servicePort),
		}

	}

	logger.Info("Horizonatal autoscaler for service running replicas", "minreplicas", service.MinReplicas)

	hpaParams := dto.HPAParams{

		Name:      fmt.Sprintf("hpa-%s", deploymentName),
		Namespace: service.Namespace,
		Labels:    labels,

		DeploymentName: fmt.Sprintf("deployment-%s", deploymentName),

		MinReplicas: int32(service.MinReplicas),
		MaxReplicas: AllowedMaxReplicas,

		TargetCPUUtilization:    Ptr(int32(TargetCPUUtilizationPercentage)),
		TargetMemoryUtilization: Ptr(int32(TargetMemoryUtilizationPercentage)),
	}

	deploymentLabels := AddToDeploymentStatus(labels, CmDeploymentStatus, "created")

	// get secrets

	secretLabels := map[string]string{
		ServiceIdLabel: service.CmId,
	}

	secrets, err := c.GetSecretsByLabels(ctx, service.Namespace, secretLabels)

	if err != nil {
		logger.Error("Error getting secrets", "error", err.Error())
		return err
	}

	deploymentValues := dto.DeploymentValues{
		Replicas:           int32(service.MinReplicas),
		Name:               fmt.Sprintf("deployment-%s", deploymentName),
		Namespace:          service.Namespace,
		Labels:             deploymentLabels,
		SelectorLabels:     selectorLabels,
		Annotations:        annotations,
		ImageRepository:    serviceImage,
		ImagePullSecret:    ImagePullSecretName,
		ImagePullPolicy:    string(corev1.PullIfNotPresent),
		ServiceAccountName: deploymentName,
		ContainerName:      AppContainerName,
		ContainerPort:      int32(servicePort),
		EnvConfigMap:       deploymentName,
		Resources:          resourceValues,
		LivenessProbe:      &httpProbe,
		ReadinessProbe:     &httpProbe,
		Secrets:            secrets,
	}

	_, updated, err := c.CreateOrUpdateServiceAccount(ctx, serviceAccountDto)

	logger.Info("Service account create or updated", "updated", updated)

	if err != nil {
		logger.Error("Error creating service account", "error", err.Error())
		return err
	}

	switch service.ServiceType {
	case models.CronJob:
		cronSchedule := service.CronSchedule
		if cronSchedule == "" {
			cronSchedule = "0 * * * *"
		}

		cronJobValues := dto.CronJobValues{
			Name:               fmt.Sprintf("cronjob-%s", deploymentName),
			Namespace:          service.Namespace,
			Labels:             deploymentLabels,
			SelectorLabels:     selectorLabels,
			Annotations:        annotations,
			Schedule:           cronSchedule,
			ConcurrencyPolicy:  "Forbid",
			ImageRepository:    serviceImage,
			ImagePullSecret:    ImagePullSecretName,
			ImagePullPolicy:    string(corev1.PullIfNotPresent),
			ServiceAccountName: deploymentName,
			ContainerName:      AppContainerName,
			ContainerPort:      int32(servicePort),
			EnvConfigMap:       deploymentName,
			Resources:          resourceValues,
			LivenessProbe:      &httpProbe,
			ReadinessProbe:     &httpProbe,
			Secrets:            secrets,
		}

		logger.Info("Deploying cronjob", "service", service.Name, "cmid", service.CmId, "schedule", cronSchedule)
		if _, err := c.CreateOrUpdateCronJob(ctx, cronJobValues); err != nil {
			logger.Error("Error creating cronjob for ", "service", service.ID, "error", err.Error())
			return err
		}
		return nil
	default:
		logger.Info("Deploying deployment", "service", service.Name, "cmid", service.CmId, "imagetag", service.ImageTag)

		cdep, err := c.CreateOrUpdateDeployment(ctx, deploymentValues)

		if err != nil {
			logger.Error("Error creating deployment for ", "service", service.ID, "error", err.Error())
			return err
		}
		logger.Debug("Updated deployment", "service", service.Name, "cmid", service.CmId, "imagetag", service.ImageTag, "dep", cdep)

		if service.ServiceType != models.Job {
			logger.Info("Deploying svc", "service", service.Name, "cmid", service.CmId, "imagetag", service.ImageTag, "servicetype", serviceValues.Type)
			_, ok, err := c.CreateOrUpdateService(ctx, serviceValues)

			logger.Debug("Updated svc", "service", service.Name, "cmid", service.CmId, "imagetag", service.ImageTag, "status", ok)

			if err != nil {
				logger.Error("Error creating service for ", "service", service.ID, "error", err.Error())
				return err
			}

			if service.ServiceType == models.WebService {
				ingressName := fmt.Sprintf("ingress-%s", deploymentName)
				host := service.PublicUrl
				if host == "" {
					host = fmt.Sprintf("%s.deploymate.net", service.CmId)
				}
				err = c.CreateHAProxyIngress(service.Namespace, ingressName, serviceValues.Name, host, 80, false, "", []string{})
				if err != nil {
					logger.Error("Error creating ingress for webservice", "service", service.ID, "error", err.Error())
					return err
				}
				logger.Info("Created ingress for webservice", "service", service.Name, "ingress", ingressName, "host", host)
			}
		}

		logger.Info("Deploying hpa", "service", service.Name, "cmid", service.CmId, "imagetag", service.ImageTag)
		hpa, ok, err := c.CreateOrUpdateHPA(ctx, hpaParams)

		if err != nil {
			logger.Error("Error creating hpa for ", "service", service.ID, "error", err.Error())
			return err
		}

		logger.Debug("Updated hpa", "service", service.Name, "cmid", service.CmId, "imagetag", service.ImageTag, "status", ok, "hpa", hpa)
		return nil
	}
}

func (c *CmClient) DeployCmCronJob(ctx context.Context, serviceIdStr string, triggeredBy string) error {
	logger = utils.GetLogger(nil, utils.GetLogOptions())

	serviceId, _ := strconv.Atoi(serviceIdStr)
	service, err := c.ServiceRepo.GetByID(uint(serviceId))
	deploymentName := service.CmId

	logger.Info("Starting cronjob deployment for service", "id", serviceId)

	if err != nil {
		logger.Error("Error fetching service", "serviceId", serviceId, "error", err.Error())
		return err
	}

	err = c.EnsureNamespaceExists(ctx, service.Namespace)
	if err != nil {
		logger.Error("Error creating namespace", "namespace", service.Namespace, "error", err.Error())
		return err
	}

	logger.Info("Ensured ", "namespace", service.Namespace)

	var namespaceLabel string
	if service.ProjectID == nil {
		namespaceLabel = "global"
	} else {
		project, err := c.ProjectRepo.FindByID(*service.ProjectID)
		if err != nil {
			logger.Error("Error finding the service project", "id", serviceId)
		} else {
			namespaceLabel = project.Name
		}
	}

	cmInputsLabel := dto.CmLabelsInput{
		Chart:            fmt.Sprintf("cm-builder-%d", service.ImageTag),
		AppName:          fmt.Sprintf("cronjob-%s", deploymentName),
		Instance:         fmt.Sprintf("cronjob-%s", deploymentName),
		Version:          fmt.Sprintf("v-%d", service.ImageTag),
		ManagedBy:        CmManagebyValue,
		ServiceId:        fmt.Sprintf("%d", service.ID),
		TriggeredBy:      triggeredBy,
		PodLogLabel:      fmt.Sprintf("%s-%d", service.CmId, service.ImageTag),
		Commit:           fmt.Sprintf("%s", service.Commit),
		BuildVersionTag:  fmt.Sprintf("%d", service.ImageTag),
		NamespaceLabel:   namespaceLabel,
		ServiceNameLabel: service.Name,
	}

	labels := BuildCmLabels(cmInputsLabel)

	cmSelectorLabelsInput := dto.CmSelectorLabelsInput{
		AppName:  fmt.Sprintf("cronjob-%s", deploymentName),
		Instance: fmt.Sprintf("cronjob-%s", deploymentName),
	}

	selectorLabels := BuildCmSelectorLabels(cmSelectorLabelsInput)

	envMappings, err := c.EnvVarMappingRepo.GetByService(ctx, uint(serviceId))
	logger.Info("Got attached environments for the service", "number", len(envMappings))
	if err != nil {
		logger.Error("Error getting env mappings", "serviceid", serviceId, "error", err.Error())
		return err
	}

	envVars := []models.EnvironmentVariable{}
	for _, envMapping := range envMappings {
		envVarSlice, err := c.EnvVarRepo.GetByEnvironmentID(ctx, uint(envMapping.EnvironmentID))
		if err != nil {
			logger.Error("Error getting env", "envid", envMapping.EnvironmentID, "error", err.Error())
			return err
		}
		envVars = append(envVars, envVarSlice...)
	}

	logger.Info("Total env vars to be created", "length", len(envVars))

	envMap, changed, err := c.CreateOrUpdateServiceEnvMap(ctx, service.Namespace, deploymentName, envVars, labels)
	if err != nil {
		logger.Error("Error creating service envs", "error", err.Error())
		return err
	}
	logger.Debug("Envs are changed ", "status", changed)

	ecrCreds, err := c.ECRClient.GetAuth(ctx)
	if err != nil {
		logger.Error("Error getting ecr creds", "error", err.Error())
		return err
	}

	imagePullRequest := dto.ImagePullSecretRequest{
		Name:      ImagePullSecretName,
		Namespace: service.Namespace,
		Username:  ecrCreds.Username,
		Password:  ecrCreds.Password,
		Registry:  ecrCreds.Registry,
	}

	err = c.CreateOrUpdateImagePullSecret(ctx, imagePullRequest)
	if err != nil {
		logger.Error("Error creating image pull secrets", "error", err.Error())
		return err
	}

	autoMountServiceAccountToken := true
	serviceAccountDto := dto.ServiceAccountDTO{
		Name:                         deploymentName,
		Namespace:                    service.Namespace,
		Labels:                       labels,
		AutomountServiceAccountToken: &autoMountServiceAccountToken,
	}

	instanceLimits, err := c.InstanceTypeRepo.FindByID(ctx, service.InstanceLimitID)
	if err != nil {
		logger.Error("Error getting instance limits", "instanceid", service.InstanceLimitID, "error", err.Error())
		return err
	}
	instanceRequests, err := c.InstanceTypeRepo.FindByID(ctx, service.InstanceRequestID)
	if err != nil {
		logger.Error("Error getting instance requests", "instanceid", service.InstanceRequestID, "error", err.Error())
		return err
	}

	resourceValues := dto.ResourceValues{
		Requests: dto.ResourceSpec{
			CPU:    instanceRequests.CPU,
			Memory: instanceRequests.RAM,
		},
		Limits: dto.ResourceSpec{
			CPU:    instanceLimits.CPU,
			Memory: instanceLimits.RAM,
		},
	}

	servicePort := service.ServicePort
	httpProbe := dto.HTTPProbe{
		Path: service.HealthEndPoint,
		Port: int32(servicePort),
	}
	serviceImage := fmt.Sprintf("%s/%s:%s-%d", ecrCreds.Registry, deploymentName, deploymentName, service.ImageTag)
	annotations := BuildAnnotation(envMap.ResourceVersion, fmt.Sprintf("%s-%s-%d", service.Name, service.Namespace, service.ImageTag))

	secretLabels := map[string]string{
		ServiceIdLabel: service.CmId,
	}

	secrets, err := c.GetSecretsByLabels(ctx, service.Namespace, secretLabels)
	if err != nil {
		logger.Error("Error getting secrets", "error", err.Error())
		return err
	}

	cronSchedule := service.CronSchedule
	if cronSchedule == "" {
		cronSchedule = "0 * * * *"
	}

	cronJobValues := dto.CronJobValues{
		Name:               fmt.Sprintf("cronjob-%s", deploymentName),
		Namespace:          service.Namespace,
		Labels:             labels,
		SelectorLabels:     selectorLabels,
		Annotations:        annotations,
		Schedule:           cronSchedule,
		ConcurrencyPolicy:  "Forbid",
		ImageRepository:    serviceImage,
		ImagePullSecret:    ImagePullSecretName,
		ImagePullPolicy:    string(corev1.PullIfNotPresent),
		ServiceAccountName: deploymentName,
		ContainerName:      AppContainerName,
		ContainerPort:      int32(servicePort),
		EnvConfigMap:       deploymentName,
		Resources:          resourceValues,
		LivenessProbe:      &httpProbe,
		ReadinessProbe:     &httpProbe,
		Secrets:            secrets,
	}

	_, updated, err := c.CreateOrUpdateServiceAccount(ctx, serviceAccountDto)
	logger.Info("Service account create or updated", "updated", updated)
	if err != nil {
		logger.Error("Error creating service account", "error", err.Error())
		return err
	}

	logger.Info("Deploying cronjob", "service", service.Name, "cmid", service.CmId, "schedule", cronSchedule)
	if _, err := c.CreateOrUpdateCronJob(ctx, cronJobValues); err != nil {
		logger.Error("Error creating cronjob for ", "service", service.ID, "error", err.Error())
		return err
	}

	logger.Debug("Cronjob env config map updated", "service", service.Name, "cmid", service.CmId, "resourceVersion", envMap.ResourceVersion)
	return nil
}

func (c *CmClient) MatchCmLabels(ctx context.Context, serviceId uint, labels map[string]string) (bool, error) {

	imageTag, err := c.ServiceRepo.GetImageTag(ctx, serviceId)

	if err != nil {
		return false, err
	}

	deploymentImageTag, err := strconv.Atoi(labels[BuildVersionTag])

	if err != nil {
		return false, err
	}

	if imageTag == deploymentImageTag {
		return true, nil
	}

	return false, errors.New("Image tag error")

}

func (c *CmClient) HandleStatusEvents(ctx context.Context, serviceEvent models.ServiceStatusEvent) {

	logger = utils.GetLogger(nil, utils.GetLogOptions())
	c.AcquireLock(ctx, fmt.Sprintf("%d", serviceEvent.ServiceID), "handler")
	defer c.ReleaseLock(ctx, fmt.Sprintf("%d", serviceEvent.ServiceID), "handler")
	// c.EventsLock.Lock(fmt.Sprintf("%d", serviceEvent.ServiceID))
	// defer c.EventsLock.Unlock(fmt.Sprintf("%d", serviceEvent.ServiceID))
	// add commit to the service event
	commit, err := c.ServiceRepo.GetCommit(ctx, serviceEvent.ServiceID)

	if err != nil {
		logger.Error("Error getting commit", "error", err.Error())
	}
	serviceEvent.Commit = commit
	if serviceEvent.Type == models.BuildSucceeded {
		// check if current deployment has the required tags else update and delete the buildjob
		logger.Info("build succeeded")
		imagetag, err := c.ServiceRepo.GetImageTag(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service imagetag", "imagetag", imagetag, "error", err.Error())
			return
		}

		if imagetag > serviceEvent.ImageTag {
			return
		}

		serviceSecondaryStatus, err := c.ServiceRepo.GetServiceSecondaryStatus(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceSecondaryStatus, "error", err.Error())
			return
		}
		if serviceSecondaryStatus == models.ServiceStatusBuildSucceeded {
			return
		}

		service, err := c.ServiceRepo.GetByID(serviceEvent.ServiceID)
		if err != nil {
			logger.Error("Error fetching service for deploy", "serviceid", serviceEvent.ServiceID, "error", err.Error())
			return
		}

		if service.ServiceType == models.CronJob {
			c.DeployCmCronJob(ctx, fmt.Sprintf("%v", serviceEvent.ServiceID), serviceEvent.TriggeredBy)
		} else {
			c.DeployCmDeployment(ctx, fmt.Sprintf("%v", serviceEvent.ServiceID), serviceEvent.TriggeredBy)
		}

		c.recordServiceEvent(ctx, &serviceEvent)
		c.ServiceRepo.UpdateServiceSecondaryStatus(ctx, serviceEvent.ServiceID, models.ServiceStatusBuildSucceeded)
	}

	if serviceEvent.Type == models.ReplicaSetCreated {

		serviceSecondaryStatus, err := c.ServiceRepo.GetServiceSecondaryStatus(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceEvent.ServiceID, "status", serviceSecondaryStatus, "error", err.Error())
			return
		}
		if serviceSecondaryStatus != models.ServiceStatusReplicaSetCreated {
			c.recordServiceEvent(ctx, &serviceEvent)
			c.ServiceRepo.UpdateServiceSecondaryStatus(ctx, serviceEvent.ServiceID, models.ServiceStatusReplicaSetCreated)

			// Create ReplicaSet record in DB
			service, err := c.ServiceRepo.GetByID(serviceEvent.ServiceID)
			if err == nil {
				uniqueID := fmt.Sprintf("%s-%d", service.CmId, service.ImageTag)
				rs := &models.ReplicaSet{
					ServiceID: service.ID,
					Version:   serviceEvent.ImageTag,
					UniqueID:  uniqueID,
					Labels:    map[string]string{"app.kubernetes.io/cm-log": fmt.Sprintf("%s-%d", service.CmId, service.ImageTag), CmCommitLabel: service.Commit},
					Status:    models.VersionUpcoming,
				}
				if err := c.ReplicaSetRepo.CreateReplicaSet(ctx, rs); err != nil {
					logger.Error("Failed to create ReplicaSet record", "serviceid", service.ID, "error", err.Error())
				}
			}
			return
		}

	}

	if serviceEvent.Type == models.ReplicaSetFailed {
		serviceSecondaryStatus, err := c.ServiceRepo.GetServiceSecondaryStatus(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceEvent.ServiceID, "status", serviceSecondaryStatus, "error", err.Error())
			return
		}

		//get the service cmId
		cmId, err := c.ServiceRepo.GetCmIdByServiceID(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service cmId", "serviceid", serviceEvent.ServiceID, "error", err.Error())
			return
		}

		uniqueID := fmt.Sprintf("%s-%d", cmId, serviceEvent.ImageTag)

		// Update ReplicaSet record in DB
		err = c.ReplicaSetRepo.UpdateReplicaSetStatus(ctx, uniqueID, models.VersionFailed)

		if err != nil {
			logger.Error("Failed to update ReplicaSet record", "serviceid", serviceEvent.ServiceID, "error", err.Error())
		}

		if serviceSecondaryStatus != models.ServiceStatusReplicaSetFailed {
			c.recordServiceEvent(ctx, &serviceEvent)
			c.ServiceRepo.UpdateServiceSecondaryStatus(ctx, serviceEvent.ServiceID, models.ServiceStatusReplicaSetFailed)
			return
		}

	}

	if serviceEvent.Type == models.ReplicaSetAvailable {
		serviceSecondaryStatus, err := c.ServiceRepo.GetServiceSecondaryStatus(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceEvent.ServiceID, "status", serviceSecondaryStatus, "error", err.Error())
			return
		}

		//get the service cmId
		cmId, err := c.ServiceRepo.GetCmIdByServiceID(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service cmId", "serviceid", serviceEvent.ServiceID, "error", err.Error())
			return
		}

		uniqueID := fmt.Sprintf("%s-%d", cmId, serviceEvent.ImageTag)

		// // Update ReplicaSet record in DB
		// err = c.ReplicaSetRepo.UpdateReplicaSetStatus(ctx, uniqueID, models.ServiceSecondaryStatus(models.ReplicaSetAvailable))
		err = c.ReplicaSetRepo.SetLiveReplicaSet(ctx, serviceEvent.ServiceID, uniqueID)

		if err != nil {
			logger.Error("Failed to update ReplicaSet record", "serviceid", serviceEvent.ServiceID, "error", err.Error())
		}

		if serviceSecondaryStatus != models.ServiceStatusReplicaSetAvl {
			c.recordServiceEvent(ctx, &serviceEvent)
			c.ServiceRepo.UpdateServiceSecondaryStatus(ctx, serviceEvent.ServiceID, models.ServiceStatusReplicaSetAvl)
			// Set ActiveTag to ImageTag when secondary status is set to replicaset_available
			if err := c.ServiceRepo.UpdateActiveTagToImageTag(ctx, serviceEvent.ServiceID); err != nil {
				logger.Error("Failed to update ActiveTag to ImageTag", "serviceid", serviceEvent.ServiceID, "error", err.Error())
			}
			return
		}

	}

	if serviceEvent.Type == models.BuildFailed {
		serviceSecondaryStatus, err := c.ServiceRepo.GetServiceSecondaryStatus(ctx, serviceEvent.ServiceID)

		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceEvent.ServiceID, "status", serviceSecondaryStatus, "error", err.Error())
			return
		}
		if serviceSecondaryStatus != models.ServiceStatusBuildFailed {
			c.recordServiceEvent(ctx, &serviceEvent)
			c.ServiceRepo.UpdateServiceSecondaryStatus(ctx, serviceEvent.ServiceID, models.ServiceStatusBuildFailed)
			return
		}

	}

	if serviceEvent.Type == models.DeployLive {

		serviceStatus, err := c.ServiceRepo.GetServiceStatusByID(ctx, uint(serviceEvent.ServiceID))
		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceEvent.ServiceID, "status", serviceStatus, "error", err.Error())
			return
		}

		if serviceStatus != models.ServiceStatusRunning {
			c.recordServiceEvent(ctx, &serviceEvent)
			err = c.ServiceRepo.UpdateServiceStatus(ctx, uint(serviceEvent.ServiceID), models.ServiceStatusRunning)
			if err != nil {
				logger.Error("Error updating service status", "serviceid", serviceEvent.ServiceID, "status", serviceStatus)
				return
			}
			return
		}
	}

	if serviceEvent.Type == models.DeployFailed {
		serviceStatus, err := c.ServiceRepo.GetServiceStatusByID(ctx, uint(serviceEvent.ServiceID))
		if err != nil {
			logger.Error("Error getting service status", "serviceid", serviceEvent.ServiceID, "status", serviceStatus, "error", err.Error())
			return
		}

		if serviceStatus != models.ServiceStatusFailed {
			// check service status if live ->
			c.recordServiceEvent(ctx, &serviceEvent)
			err = c.ServiceRepo.UpdateServiceStatus(ctx, uint(serviceEvent.ServiceID), models.ServiceStatusFailed)

			if err != nil {
				logger.Error("Error updating service status", "serviceid", serviceEvent.ServiceID, "status", serviceStatus)
				return
			}
			return
		}

	}

}

func (c *CmClient) DeleteServiceResources(
	ctx context.Context,
	service *models.Service,
) error {

	logger = utils.GetLogger(nil, utils.GetLogOptions())

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	deploymentName := service.CmId

	ignoreNotFound := func(err error) error {
		if err != nil && !apierrors.IsNotFound(err) {
			return err
		}
		return nil
	}

	if service.ServiceType == models.RedisService {
		if err := c.KubeClient.
			AppsV1().
			Deployments(service.Namespace).
			Delete(ctx, fmt.Sprintf("deployment-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
			if err := ignoreNotFound(err); err != nil {
				return fmt.Errorf("failed to delete Redis deployment %s: %w", deploymentName, err)
			}
		}

		if err := c.KubeClient.
			CoreV1().
			Services(service.Namespace).
			Delete(ctx, fmt.Sprintf("deployment-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
			if err := ignoreNotFound(err); err != nil {
				return fmt.Errorf("failed to delete Redis service %s: %w", deploymentName, err)
			}
		}

		if err := c.KubeClient.
			CoreV1().
			PersistentVolumeClaims(service.Namespace).
			Delete(ctx, fmt.Sprintf("redis-data-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
			if err := ignoreNotFound(err); err != nil {
				return fmt.Errorf("failed to delete Redis pvc %s: %w", deploymentName, err)
			}
		}

		return nil
	}

	if service.ServiceType == models.CronJob {
		name := fmt.Sprintf("cronjob-%s", deploymentName)
		logger.Info("deleting cronjob ", "name", name)
		if err := c.KubeClient.
			BatchV1().
			CronJobs(service.Namespace).
			Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
			logger.Info("deleting cronjob update ", "name", name, "error", err)
			if err := ignoreNotFound(err); err != nil {
				logger.Error("failed to delete CronJob", "name", name, "error", err)
				return fmt.Errorf("failed to delete CronJob %s: %w", name, err)
			}
		}
	} else {
		// 1️⃣ Delete HPA
		logger.Info("deleting HPA ", "name", fmt.Sprintf("hpa-%s", deploymentName))
		if err := c.KubeClient.
			AutoscalingV2().
			HorizontalPodAutoscalers(service.Namespace).
			Delete(ctx, fmt.Sprintf("hpa-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
			logger.Info("deleting HPA update", "name", fmt.Sprintf("hpa-%s", deploymentName), "error", err)
			if err := ignoreNotFound(err); err != nil {
				logger.Error("failed to delete HPA ", "name", fmt.Sprintf("hpa-%s", deploymentName), "error", err)
				return fmt.Errorf("failed to delete HPA %s: %w", fmt.Sprintf("hpa-%s", deploymentName), err)
			}
		}

		// 2️⃣ Delete Service
		if service.ServiceType == models.WebService {
			logger.Info("deleting svc ", "name", fmt.Sprintf("deployment-%s", deploymentName))
			if err := c.KubeClient.
				CoreV1().
				Services(service.Namespace).
				Delete(ctx, fmt.Sprintf("deployment-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
				logger.Info("deleting svc update ", "name", fmt.Sprintf("deployment-%s", deploymentName), "error", err)
				if err := ignoreNotFound(err); err != nil {
					logger.Error("failed to delete Service", "name", fmt.Sprintf("deployment-%s", deploymentName), "error", err)
					return fmt.Errorf("failed to delete Service %s: %w", fmt.Sprintf("deployment-%s", deploymentName), err)
				}
			}

			logger.Info("deleting ingress", "name", fmt.Sprintf("ingress-%s", deploymentName))
			if err := c.KubeClient.
				NetworkingV1().
				Ingresses(service.Namespace).
				Delete(ctx, fmt.Sprintf("ingress-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
				logger.Info("deleting ingress update", "name", fmt.Sprintf("ingress-%s", deploymentName), "error", err)
				if err := ignoreNotFound(err); err != nil {
					logger.Error("failed to delete Ingress", "name", fmt.Sprintf("ingress-%s", deploymentName), "error", err)
					return fmt.Errorf("failed to delete Ingress %s: %w", fmt.Sprintf("ingress-%s", deploymentName), err)
				}
			}
		}

		// 3️⃣ Delete Deployment
		logger.Info("deleting deployment ", "name", fmt.Sprintf("deployment-%s", deploymentName))
		if err := c.KubeClient.
			AppsV1().
			Deployments(service.Namespace).
			Delete(ctx, fmt.Sprintf("deployment-%s", deploymentName), metav1.DeleteOptions{}); err != nil {
			logger.Info("deleting deployment update ", "name", fmt.Sprintf("deployment-%s", deploymentName), "error", err)
			if err := ignoreNotFound(err); err != nil {
				logger.Error("failed to delete Deployment", "name", fmt.Sprintf("deployment-%s", deploymentName), "error", err)
				return fmt.Errorf("failed to delete Deployment %s: %w", fmt.Sprintf("deployment-%s", deploymentName), err)
			}
		}
	}

	// 4️⃣ Delete ConfigMap
	logger.Info("deleting configmap ", "name", deploymentName)
	if err := c.KubeClient.
		CoreV1().
		ConfigMaps(service.Namespace).
		Delete(ctx, deploymentName, metav1.DeleteOptions{}); err != nil {
		logger.Info("deleting configmap update ", "name", deploymentName, "error", err)
		if err := ignoreNotFound(err); err != nil {
			logger.Error("failed to delete ConfigMap", "name", deploymentName, "error", err)
			return fmt.Errorf("failed to delete ConfigMap %s: %w", deploymentName, err)
		}
	}

	// 5️⃣ Delete ServiceAccount
	logger.Info("deleting serviceaccount", "name", deploymentName)
	if err := c.KubeClient.
		CoreV1().
		ServiceAccounts(service.Namespace).
		Delete(ctx, deploymentName, metav1.DeleteOptions{}); err != nil {
		logger.Info("deleting serviceaccount update", "name", deploymentName, "error", err)
		if err := ignoreNotFound(err); err != nil {
			logger.Error("failed to delete ServiceAccount", "name", deploymentName, "error", err)
			return fmt.Errorf("failed to delete ServiceAccount %s: %w", deploymentName, err)
		}
	}

	return nil
}
