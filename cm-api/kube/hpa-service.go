package kube

import (
	"cm-api/dto"
	"context"
	"reflect"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateOrUpdateHPA(
	ctx context.Context,
	p dto.HPAParams,
) (*autoscalingv2.HorizontalPodAutoscaler, bool, error) {

	var metrics []autoscalingv2.MetricSpec

	if p.TargetCPUUtilization != nil {
		metrics = append(metrics, autoscalingv2.MetricSpec{
			Type: autoscalingv2.ResourceMetricSourceType,
			Resource: &autoscalingv2.ResourceMetricSource{
				Name: "cpu",
				Target: autoscalingv2.MetricTarget{
					Type:               autoscalingv2.UtilizationMetricType,
					AverageUtilization: p.TargetCPUUtilization,
				},
			},
		})
	}

	if p.TargetMemoryUtilization != nil {
		metrics = append(metrics, autoscalingv2.MetricSpec{
			Type: autoscalingv2.ResourceMetricSourceType,
			Resource: &autoscalingv2.ResourceMetricSource{
				Name: "memory",
				Target: autoscalingv2.MetricTarget{
					Type:               autoscalingv2.UtilizationMetricType,
					AverageUtilization: p.TargetMemoryUtilization,
				},
			},
		})
	}

	desired := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      p.Name,
			Namespace: p.Namespace,
			Labels:    p.Labels,
		},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       p.DeploymentName,
			},
			MinReplicas: &p.MinReplicas,
			MaxReplicas: p.MaxReplicas,
			Metrics:     metrics,
		},
	}

	existing, err := c.KubeClient.AutoscalingV2().
		HorizontalPodAutoscalers(p.Namespace).
		Get(ctx, p.Name, metav1.GetOptions{})

	if apierrors.IsNotFound(err) {
		hpa, err := c.KubeClient.AutoscalingV2().
			HorizontalPodAutoscalers(p.Namespace).
			Create(ctx, desired, metav1.CreateOptions{})
		return hpa, true, err
	}

	if err != nil {
		return nil, false, err
	}

	changed := false

	if !reflect.DeepEqual(existing.Labels, desired.Labels) {
		existing.Labels = desired.Labels
		changed = true
	}

	if !reflect.DeepEqual(existing.Spec.Metrics, desired.Spec.Metrics) {
		existing.Spec.Metrics = desired.Spec.Metrics
		changed = true
	}

	if !reflect.DeepEqual(existing.Spec.ScaleTargetRef, desired.Spec.ScaleTargetRef) {
		existing.Spec.ScaleTargetRef = desired.Spec.ScaleTargetRef
		changed = true
	}

	if existing.Spec.MaxReplicas != desired.Spec.MaxReplicas {
		existing.Spec.MaxReplicas = desired.Spec.MaxReplicas
		changed = true
	}

	if existing.Spec.MinReplicas == nil || *existing.Spec.MinReplicas != *desired.Spec.MinReplicas {
		existing.Spec.MinReplicas = desired.Spec.MinReplicas
		changed = true
	}

	if !changed {
		return existing, false, nil
	}

	updated, err := c.KubeClient.AutoscalingV2().
		HorizontalPodAutoscalers(p.Namespace).
		Update(ctx, existing, metav1.UpdateOptions{})

	return updated, true, err
}
