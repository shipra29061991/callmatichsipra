package kube

import (
	"cm-api/dto"
	"cm-api/models"
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) ScaleDeployment(ctx context.Context, namespace string, deploymentName string, replicas int32) error {
	deployment, err := c.KubeClient.
		AppsV1().
		Deployments(namespace).
		Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		return err
	}

	deployment.Spec.Replicas = Ptr(replicas)

	_, err = c.KubeClient.
		AppsV1().
		Deployments(namespace).
		Update(ctx, deployment, metav1.UpdateOptions{})

	return err
}

func (c *CmClient) DeleteIngress(ctx context.Context, namespace string, ingressName string) error {
	err := c.KubeClient.
		NetworkingV1().
		Ingresses(namespace).
		Delete(ctx, ingressName, metav1.DeleteOptions{})

	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	return nil
}

func (c *CmClient) buildHPAParams(service *models.Service) dto.HPAParams {
	return dto.HPAParams{
		Name:      fmt.Sprintf("hpa-%s", service.CmId),
		Namespace: service.Namespace,
		Labels: BuildCmLabels(dto.CmLabelsInput{
			Chart:            fmt.Sprintf("cm-builder-%d", service.ImageTag),
			AppName:          fmt.Sprintf("deployment-%s", service.CmId),
			Instance:         fmt.Sprintf("deployment-%s", service.CmId),
			Version:          fmt.Sprintf("v-%d", service.ImageTag),
			ManagedBy:        CmManagebyValue,
			ServiceId:        fmt.Sprintf("%d", service.ID),
			TriggeredBy:      "system",
			PodLogLabel:      fmt.Sprintf("%s-%d", service.CmId, service.ImageTag),
			Commit:           fmt.Sprintf("%s", service.Commit),
			BuildVersionTag:  fmt.Sprintf("%d", service.ImageTag),
			NamespaceLabel:   service.Namespace,
			ServiceNameLabel: service.Name,
		}),
		DeploymentName:          fmt.Sprintf("deployment-%s", service.CmId),
		MinReplicas:             int32(service.MinReplicas),
		MaxReplicas:             AllowedMaxReplicas,
		TargetCPUUtilization:    Ptr(int32(TargetCPUUtilizationPercentage)),
		TargetMemoryUtilization: Ptr(int32(TargetMemoryUtilizationPercentage)),
	}
}

func (c *CmClient) ensureSuspendedHPA(ctx context.Context, service *models.Service) error {
	params := c.buildHPAParams(service)
	params.MinReplicas = 0
	params.MaxReplicas = 0

	_, _, err := c.CreateOrUpdateHPA(ctx, params)
	return err
}

func (c *CmClient) ensureActiveHPA(ctx context.Context, service *models.Service) error {
	params := c.buildHPAParams(service)
	_, _, err := c.CreateOrUpdateHPA(ctx, params)
	return err
}

func (c *CmClient) ensureIngress(ctx context.Context, service *models.Service) error {
	if service.ServiceType != models.WebService {
		return nil
	}

	host := service.PublicUrl
	if host == "" {
		host = fmt.Sprintf("%s.deploymate.net", service.CmId)
	}

	return c.CreateHAProxyIngress(
		service.Namespace,
		fmt.Sprintf("ingress-%s", service.CmId),
		fmt.Sprintf("deployment-%s", service.CmId),
		host,
		80,
		false,
		"",
		[]string{},
	)
}

func (c *CmClient) createLifecycleEvent(ctx context.Context, serviceID uint, eventType models.ServiceEventType, message string) error {
	return c.recordServiceEvent(ctx, &models.ServiceStatusEvent{
		ServiceID:   serviceID,
		Category:    models.CategoryService,
		Type:        eventType,
		Message:     message,
		TriggeredBy: "user",
		OccurredAt:  time.Now(),
	})
}

func (c *CmClient) SuspendService(ctx context.Context, service *models.Service) error {
	if service.ServiceType == models.Job {
		return fmt.Errorf("suspend is not supported for background worker services")
	}

	if service.ServiceType == models.CronJob {
		cronJobName := fmt.Sprintf("cronjob-%s", service.CmId)
		cronJob, err := c.KubeClient.BatchV1().CronJobs(service.Namespace).Get(ctx, cronJobName, metav1.GetOptions{})
		if err != nil {
			return err
		}

		suspended := true
		cronJob.Spec.Suspend = &suspended

		if _, err := c.KubeClient.BatchV1().CronJobs(service.Namespace).Update(ctx, cronJob, metav1.UpdateOptions{}); err != nil {
			return err
		}

		if err := c.ServiceRepo.UpdateServiceStatus(ctx, service.ID, models.ServiceStatusSuspended); err != nil {
			return err
		}

		return c.createLifecycleEvent(ctx, service.ID, models.ServiceSuspended, "Service suspended")
	}

	deploymentName := fmt.Sprintf("deployment-%s", service.CmId)

	if service.ServiceType == models.RedisService {
		if err := c.ScaleDeployment(ctx, service.Namespace, deploymentName, 0); err != nil {
			return err
		}

		if err := c.ServiceRepo.UpdateServiceStatus(ctx, service.ID, models.ServiceStatusSuspended); err != nil {
			return err
		}

		return c.createLifecycleEvent(ctx, service.ID, models.ServiceSuspended, "Service suspended")
	}

	if err := c.ensureSuspendedHPA(ctx, service); err != nil {
		return err
	}

	if err := c.ScaleDeployment(ctx, service.Namespace, deploymentName, 0); err != nil {
		return err
	}

	if err := c.DeleteIngress(ctx, service.Namespace, fmt.Sprintf("ingress-%s", service.CmId)); err != nil {
		return err
	}

	if err := c.ServiceRepo.UpdateServiceStatus(ctx, service.ID, models.ServiceStatusSuspended); err != nil {
		return err
	}

	return c.createLifecycleEvent(ctx, service.ID, models.ServiceSuspended, "Service suspended")
}

func (c *CmClient) ResumeService(ctx context.Context, service *models.Service) error {
	if service.ServiceType == models.CronJob {
		return fmt.Errorf("resume is not supported for cronjob services")
	}

	if service.ServiceType == models.Job {
		return fmt.Errorf("resume is not supported for background worker services")
	}

	deploymentName := fmt.Sprintf("deployment-%s", service.CmId)

	if service.ServiceType == models.RedisService {
		if err := c.ScaleDeployment(ctx, service.Namespace, deploymentName, int32(service.MinReplicas)); err != nil {
			return err
		}

		if err := c.ServiceRepo.UpdateServiceStatus(ctx, service.ID, models.ServiceStatusRunning); err != nil {
			return err
		}

		return c.createLifecycleEvent(ctx, service.ID, models.ServiceResumed, "Service resumed")
	}

	if err := c.ensureActiveHPA(ctx, service); err != nil {
		return err
	}

	if err := c.ScaleDeployment(ctx, service.Namespace, deploymentName, int32(service.MinReplicas)); err != nil {
		return err
	}

	if err := c.ensureIngress(ctx, service); err != nil {
		return err
	}

	if err := c.ServiceRepo.UpdateServiceStatus(ctx, service.ID, models.ServiceStatusRunning); err != nil {
		return err
	}

	return c.createLifecycleEvent(ctx, service.ID, models.ServiceResumed, "Service resumed")
}
