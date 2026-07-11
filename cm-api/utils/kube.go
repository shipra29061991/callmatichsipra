package utils

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func GetPodsForDeployment(
	ctx context.Context,
	client kubernetes.Interface,
	namespace, deployment string,
) ([]string, error) {

	dep, err := client.AppsV1().
		Deployments(namespace).
		Get(ctx, deployment, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	selector := metav1.FormatLabelSelector(dep.Spec.Selector)

	pods, err := client.CoreV1().
		Pods(namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: selector,
		})
	if err != nil {
		return nil, err
	}

	var names []string
	for _, p := range pods.Items {
		names = append(names, p.Name)
	}
	return names, nil
}
