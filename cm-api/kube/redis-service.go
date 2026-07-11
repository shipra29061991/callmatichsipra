package kube

import (
	"cm-api/dto"
	"cm-api/models"
	"context"
	"fmt"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	RedisImage       = "redis:7.2"
	RedisPort        = 6379
	RedisStorageSize = "5Gi"
)

func IsRedisCompatibleInstance(instance models.InstanceType) bool {
	cpuQuantity := resource.MustParse(instance.CPU)
	memoryQuantity := resource.MustParse(instance.RAM)
	cpuMilli := cpuQuantity.MilliValue()
	memoryBytes := memoryQuantity.Value()
	memoryMi := memoryBytes / (1024 * 1024)

	return cpuMilli >= 250 && cpuMilli <= 2000 && memoryMi >= 256 && memoryMi <= 4096
}

func RedisMaxConnectionsForInstance(instance *models.InstanceType) int {
	if instance == nil {
		return 500
	}

	memoryQuantity := resource.MustParse(instance.RAM)
	memoryMi := memoryQuantity.Value() / (1024 * 1024)

	switch {
	case memoryMi <= 256:
		return 500
	case memoryMi <= 512:
		return 1000
	case memoryMi <= 1024:
		return 2000
	case memoryMi <= 2048:
		return 4000
	default:
		return 8000
	}
}

func (c *CmClient) DeployRedisService(ctx context.Context, service *models.Service) error {
	if err := c.EnsureNamespaceExists(ctx, service.Namespace); err != nil {
		return err
	}

	instanceLimits, err := c.InstanceTypeRepo.FindByID(ctx, service.InstanceLimitID)
	if err != nil {
		return err
	}

	instanceRequests, err := c.InstanceTypeRepo.FindByID(ctx, service.InstanceRequestID)
	if err != nil {
		return err
	}

	if service.MaxConnections == 0 {
		service.MaxConnections = RedisMaxConnectionsForInstance(instanceLimits)
	}

	cmInputsLabel := dto.CmLabelsInput{
		Chart:            fmt.Sprintf("redis-%d", service.ImageTag),
		AppName:          fmt.Sprintf("deployment-%s", service.CmId),
		Instance:         fmt.Sprintf("deployment-%s", service.CmId),
		Version:          fmt.Sprintf("v-%d", service.ImageTag),
		ManagedBy:        CmManagebyValue,
		ServiceId:        fmt.Sprintf("%d", service.ID),
		PodLogLabel:      fmt.Sprintf("%s-%d", service.CmId, service.ImageTag),
		BuildVersionTag:  fmt.Sprintf("%d", service.ImageTag),
		NamespaceLabel:   service.Namespace,
		ServiceNameLabel: service.Name,
	}

	labels := BuildCmLabels(cmInputsLabel)
	selectorLabels := BuildCmSelectorLabels(dto.CmSelectorLabelsInput{
		AppName:  fmt.Sprintf("deployment-%s", service.CmId),
		Instance: fmt.Sprintf("deployment-%s", service.CmId),
	})

	pvcName := fmt.Sprintf("redis-data-%s", service.CmId)
	storageClassName := "gp2"

	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pvcName,
			Namespace: service.Namespace,
			Labels:    labels,
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(RedisStorageSize),
				},
			},
			StorageClassName: &storageClassName,
		},
	}

	if _, err := c.CreateOrUpdatePersistentVolumeClaim(ctx, pvc); err != nil {
		return err
	}

	deploymentValues := dto.DeploymentValues{
		Replicas:        1,
		Name:            fmt.Sprintf("deployment-%s", service.CmId),
		Namespace:       service.Namespace,
		Labels:          labels,
		SelectorLabels:  selectorLabels,
		Annotations:     BuildAnnotation("", fmt.Sprintf("%s-%d", service.Name, service.ImageTag)),
		ImageRepository: RedisImage,
		ImagePullPolicy: string(corev1.PullIfNotPresent),
		ContainerName:   "redis",
		ContainerPort:   RedisPort,
		PortName:        "redis",
		Command:         []string{"redis-server"},
		Args:            []string{"--appendonly", "yes", "--dir", "/data", "--maxclients", strconv.Itoa(service.MaxConnections)},
		Resources: dto.ResourceValues{
			Requests: dto.ResourceSpec{
				CPU:    instanceRequests.CPU,
				Memory: instanceRequests.RAM,
			},
			Limits: dto.ResourceSpec{
				CPU:    instanceLimits.CPU,
				Memory: instanceLimits.RAM,
			},
		},
		ExtraVolumes: []corev1.Volume{
			{
				Name: "redis-data",
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: pvcName,
					},
				},
			},
		},
		ExtraVolumeMounts: []corev1.VolumeMount{
			{
				Name:      "redis-data",
				MountPath: "/data",
			},
		},
	}

	if _, err := c.CreateOrUpdateDeployment(ctx, deploymentValues); err != nil {
		return err
	}

	_, _, err = c.CreateOrUpdateService(ctx, dto.ServiceParams{
		Name:       fmt.Sprintf("deployment-%s", service.CmId),
		Namespace:  service.Namespace,
		Labels:     labels,
		Selector:   selectorLabels,
		Type:       "ClusterIP",
		Port:       RedisPort,
		TargetPort: RedisPort,
	})

	return err
}
