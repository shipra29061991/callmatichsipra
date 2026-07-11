package kube

import (
	"cm-api/dto"
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func LastReplicaSetUpdate(rs *appsv1.ReplicaSet) time.Time {
	var LastTransitionTime time.Time
	for _, c := range rs.Status.Conditions {
		if !c.LastTransitionTime.IsZero() && LastTransitionTime.Before(c.LastTransitionTime.Time) {
			LastTransitionTime = c.LastTransitionTime.Time
		}
	}
	return LastTransitionTime
}

// func (cm *CmClient) GetDeploymentReplicaSetRevisions(
// 	ctx context.Context,
// 	namespace string,
// 	deploymentName string,
// ) ([]dto.ReplicaSetRevision, error) {

// 	logger := utils.GetLogger(nil, utils.GetLogOptions())

// 	client := cm.KubeClient
// 	// 1. Get Deployment
// 	deploy, err := client.AppsV1().
// 		Deployments(namespace).
// 		Get(ctx, deploymentName, metav1.GetOptions{})

// 	if err != nil {
// 		return nil, err
// 	}

// 	// Convert selector to string
// 	selector, err := metav1.LabelSelectorAsSelector(deploy.Spec.Selector)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// 2. List ONLY ReplicaSets matching deployment selector
// 	rsList, err := client.AppsV1().
// 		ReplicaSets(namespace).
// 		List(ctx, metav1.ListOptions{
// 			LabelSelector: selector.String(),
// 		})

// 	if errors.IsNotFound(err) {
// 		return []dto.ReplicaSetRevision{}, nil
// 	}

// 	if err != nil {
// 		return nil, err
// 	}

// 	var result []dto.ReplicaSetRevision

// 	// 3. Filter by owner (extra safety)
// 	for _, rs := range rsList.Items {

// 		if !metav1.IsControlledBy(&rs, deploy) {
// 			continue
// 		}

// 		var revision int64
// 		if revStr, ok := rs.Annotations["deployment.kubernetes.io/revision"]; ok {
// 			if rev, err := strconv.ParseInt(revStr, 10, 64); err == nil {
// 				revision = rev
// 			}
// 		}

// 		logger.Info("got last update time of replicaset", "update_at", LastReplicaSetUpdate(&rs))

// 		result = append(result, dto.ReplicaSetRevision{
// 			Name:            rs.Name,
// 			Revision:        revision,
// 			DisplayRevision: rs.Labels["app.kubernetes.io/cm-log"],
// 			Labels:          rs.Labels,
// 			UID:             rs.UID,
// 			UpdateAt:        LastReplicaSetUpdate(&rs),
// 		})
// 	}

// 	// 4. Sort by revision (old → new)
// 	sort.Slice(result, func(i, j int) bool {
// 		return result[i].Revision < result[j].Revision
// 	})

// 	return result, nil
// }

func (cm *CmClient) GetPodsForReplicaSet(
	ctx context.Context,
	namespace string,
	imageTag string,
	cmId string,
) ([]dto.PodDTO, error) {

	client := cm.KubeClient
	podList, err := client.CoreV1().
		Pods(namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: fmt.Sprintf("%s=deployment-%s, %s=%s-%s", DeploymentNameLabel, cmId, CmPodLogLabel, cmId, imageTag),
		})
	if err != nil {
		return nil, err
	}

	var pods []dto.PodDTO

	for _, pod := range podList.Items {

		reason, message := extractPodFailureReason(&pod)

		pods = append(pods, dto.PodDTO{
			Name:      pod.Name,
			Phase:     pod.Status.Phase,
			Reason:    reason,
			Message:   message,
			NodeName:  pod.Spec.NodeName,
			StartTime: pod.Status.StartTime,
		})
	}

	return pods, nil
}

func extractPodFailureReason(pod *corev1.Pod) (string, string) {

	// Pod-level reason
	if pod.Status.Reason != "" {
		return pod.Status.Reason, pod.Status.Message
	}

	// Container-level reason
	for _, cs := range pod.Status.ContainerStatuses {
		if cs.State.Waiting != nil {
			return cs.State.Waiting.Reason, cs.State.Waiting.Message
		}
		if cs.State.Terminated != nil {
			return cs.State.Terminated.Reason, cs.State.Terminated.Message
		}
	}

	return "", ""
}

// GetReplicaSetStatus determines if the replicaset is live, upcoming, or inactive/past.
// func GetReplicaSetStatus(val string, svc *models.Service) (dto.ReplicaSetStatus, int, error) {
// 	parts := strings.Split(val, "-")
// 	if len(parts) < 2 {
// 		return "", 0, fmt.Errorf("label value %q does not contain a tag", val)
// 	}
// 	tagStr := parts[1]
// 	tag, err := strconv.Atoi(tagStr)
// 	if err != nil {
// 		return "", 0, fmt.Errorf("invalid image tag: %v", err)
// 	}
// 	switch {
// 	case tag == svc.ActiveTag:
// 		return dto.ReplicaSetLive, tag, nil
// 	case tag == svc.ImageTag:
// 		if svc.SecondaryStatus == models.ServiceStatusReplicaSetFailed {
// 			return dto.ReplicaSetFailed, tag, nil
// 		}
// 		return dto.ReplicaSetUpcoming, tag, nil
// 	default:
// 		return dto.ReplicaSetPast, tag, nil
// 	}
// }
