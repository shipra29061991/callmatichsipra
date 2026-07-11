package kube

import (
	"cm-api/dto"
	"cm-api/models"
	"context"
	"encoding/json"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func BuildCmLabels(in dto.CmLabelsInput) map[string]string {
	return map[string]string{
		"app.cm/chart":               in.Chart,
		"app.kubernetes.io/name":     in.AppName,
		DeploymentNameLabel:          in.AppName,
		"app.kubernetes.io/instance": in.Instance,
		"app.kubernetes.io/version":  in.Version,
		CmMangebyLabel:               in.ManagedBy,
		ServiceIdLabel:               in.ServiceId,
		TriggeredByLabel:             in.TriggeredBy,
		CmPodLogLabel:                in.PodLogLabel,
		BuildVersionTag:              in.BuildVersionTag,
		CmCommitLabel:                in.Commit,
		ServiceNameLabel:             in.ServiceNameLabel,
		NamespaceLabel:               in.NamespaceLabel,
		CmClientId:                   in.ClientId,
	}
}

func BuildCmSelectorLabels(in dto.CmSelectorLabelsInput) map[string]string {
	return map[string]string{
		CmAppNameLabel:     in.AppName,
		CmAppInstanceLabel: in.Instance,
	}
}

func BuildAnnotation(mapVersion string, ImageTag string) map[string]string {
	return map[string]string{
		"cm-deployment-hash": fmt.Sprintf("%s-%s", ImageTag, mapVersion),
	}
}

func Ptr[T any](v T) *T {
	return &v
}

func AddToDeploymentStatus(m map[string]string, key, value string) map[string]string {
	if m == nil {
		m = make(map[string]string)
	}

	m[key] = value
	return m
}

func (c *CmClient) PatchDeploymentLabels(
	ctx context.Context,
	namespace string,
	deploymentName string,
	labels map[string]string,
) (*appsv1.Deployment, error) {

	if c.KubeClient == nil {
		return nil, fmt.Errorf("kube client is nil")
	}

	patch := map[string]interface{}{
		"metadata": map[string]interface{}{
			"labels": labels,
		},
	}

	patchBytes, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal patch: %w", err)
	}

	deployment, err := c.KubeClient.
		AppsV1().
		Deployments(namespace).
		Patch(
			ctx,
			deploymentName,
			types.StrategicMergePatchType,
			patchBytes,
			metav1.PatchOptions{},
		)

	if err != nil {
		return nil, fmt.Errorf("failed to patch deployment %s/%s labels: %w",
			namespace, deploymentName, err)
	}

	return deployment, nil
}

func BuildRolloutServiceStatusEvent(
	serviceID uint,
	deploymentID string,
	workflowID string,
	triggeredBy string, // system | user | pipeline | autoscaler
	success bool,
	reason string, // e.g. NewReplicaSetAvailable, ProgressDeadlineExceeded, ImagePullBackOff
	message string, // human-readable message
	metadata models.JSONMap, // optional (can be nil)
	imageTag int,
) *models.ServiceStatusEvent {

	eventType := models.DeployFailed
	if success {
		eventType = models.DeployLive
	}

	if metadata == nil {
		metadata = models.JSONMap{}
	}

	// Attach reason in metadata for traceability
	metadata["reason"] = reason

	return &models.ServiceStatusEvent{
		ServiceID: serviceID,

		Category: models.CategoryDeploy,
		Type:     eventType,

		Message:  message,
		Metadata: metadata,

		TriggeredBy: triggeredBy,

		DeploymentID: deploymentID,
		WorkflowID:   workflowID,

		OccurredAt: time.Now().UTC(),
		ImageTag:   imageTag,
	}
}

func BuildDeploymentObservedSummaryMap(d *appsv1.Deployment) map[string]any {
	summary := map[string]any{
		"kind":      "Deployment",
		"namespace": d.Namespace,
		"name":      d.Name,
		"status":    "unknown",
		"counts": map[string]int32{
			"replicas":    d.Status.Replicas,
			"updated":     d.Status.UpdatedReplicas,
			"ready":       d.Status.ReadyReplicas,
			"available":   d.Status.AvailableReplicas,
			"unavailable": d.Status.UnavailableReplicas,
		},
		"times": map[string]string{},
	}

	for _, c := range d.Status.Conditions {
		if !c.LastUpdateTime.IsZero() {
			summary["times"].(map[string]string)[string(c.Type)] =
				c.LastUpdateTime.Time.Format(time.RFC3339)
		}

		switch c.Type {
		case appsv1.DeploymentAvailable:
			if c.Status == "True" {
				summary["status"] = "available"
				summary["reason"] = c.Reason
				summary["message"] = c.Message
				return summary
			}

		case appsv1.DeploymentProgressing:
			if c.Status == "False" {
				summary["status"] = "failed"
				summary["reason"] = c.Reason
				summary["message"] = c.Message
				return summary
			}
			if c.Status == "True" {
				summary["status"] = "progressing"
				summary["reason"] = c.Reason
				summary["message"] = c.Message
			}
		}
	}

	return summary
}

func BuildJobObservedSummaryMap(j *batchv1.Job) map[string]any {
	summary := map[string]any{
		"kind":      "Job",
		"namespace": j.Namespace,
		"name":      j.Name,
		"status":    "running",
		"counts": map[string]int32{
			"active":    j.Status.Active,
			"succeeded": j.Status.Succeeded,
			"failed":    j.Status.Failed,
		},
		"times": map[string]string{},
	}

	for _, c := range j.Status.Conditions {
		if !c.LastTransitionTime.IsZero() {
			summary["times"].(map[string]string)[string(c.Type)] =
				c.LastTransitionTime.Time.Format(time.RFC3339)
		}

		if c.Type == batchv1.JobComplete && c.Status == "True" {
			summary["status"] = "completed"
			summary["reason"] = c.Reason
			summary["message"] = c.Message
			return summary
		}

		if c.Type == batchv1.JobFailed && c.Status == "True" {
			summary["status"] = "failed"
			summary["reason"] = c.Reason
			summary["message"] = c.Message
			return summary
		}
	}

	return summary
}
