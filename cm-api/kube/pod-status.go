package kube

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const (
	ImagePullFailed      = "IMAGE_PULL_FAILED"
	ContainerFailedStart = "CONTAINER_FAILED_START"

	RuntimeCrash       = "RUNTIME_CRASH"
	OOMKilled          = "OOM_KILLED"
	ProcessExitNonZero = "PROCESS_EXIT_NON_ZERO"
	NodeEvicted        = "NODE_EVICTED"
	ReasonUnknown      = "UNKNOWN_REASON"
)

// CheckDeploymentPodStartFailure inspects pods of a deployment and
// returns the failure reason if pods failed to start.
func CheckDeploymentPodStartFailure(
	ctx context.Context,
	client kubernetes.Interface,
	deploy *appsv1.Deployment,
) (string, error) {

	selector := metav1.FormatLabelSelector(deploy.Spec.Selector)

	podList, err := client.CoreV1().
		Pods(deploy.Namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: selector,
		})
	if err != nil {
		return "", err
	}

	for _, pod := range podList.Items {
		// Ignore succeeded pods
		if pod.Status.Phase == corev1.PodSucceeded {
			continue
		}

		for _, cs := range pod.Status.ContainerStatuses {

			// Waiting state (most common for startup failures)
			if cs.State.Waiting != nil {
				switch cs.State.Waiting.Reason {
				case "ErrImagePull", "ImagePullBackOff":
					return ImagePullFailed, nil

				case "CrashLoopBackOff", "RunContainerError":
					return ContainerFailedStart, nil
				}
			}

			// Terminated immediately after start
			if cs.State.Terminated != nil {
				if cs.State.Terminated.ExitCode != 0 {
					return ContainerFailedStart, nil
				}
			}
		}
	}

	return "", nil
}

func DetectDeploymentRuntimePodFailure(
	ctx context.Context,
	client kubernetes.Interface,
	deploy *appsv1.Deployment,
) (reason string, err error) {

	selector := metav1.FormatLabelSelector(deploy.Spec.Selector)

	pods, err := client.CoreV1().
		Pods(deploy.Namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: selector,
		})
	if err != nil {
		return "", err
	}

	for _, pod := range pods.Items {

		// Pod eviction
		if pod.Status.Reason == "Evicted" {
			return NodeEvicted, nil
		}

		for _, cs := range pod.Status.ContainerStatuses {

			// We only care about containers that ran successfully before
			if cs.LastTerminationState.Terminated == nil {
				continue
			}

			last := cs.LastTerminationState.Terminated

			// OOM Kill
			if last.Reason == "OOMKilled" {
				return OOMKilled, nil
			}

			// Crashed after running
			if last.ExitCode != 0 {

				// Common runtime crash patterns
				switch cs.State.Waiting.Reason {
				case "CrashLoopBackOff":
					return RuntimeCrash, nil
				}

				return ProcessExitNonZero, nil
			}
		}
	}

	return "", nil
}
