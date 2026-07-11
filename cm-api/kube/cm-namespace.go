package kube

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) EnsureNamespaceExists(
	ctx context.Context,
	namespace string,
) error {

	// Try to get the namespace
	_, err := c.KubeClient.
		CoreV1().
		Namespaces().
		Get(ctx, namespace, metav1.GetOptions{})

	// Namespace already exists
	if err == nil {
		return nil
	}

	// If error is NOT "NotFound", return it
	if !apierrors.IsNotFound(err) {
		return err
	}

	// Namespace does not exist → create it
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: namespace,
		},
	}

	_, err = c.KubeClient.
		CoreV1().
		Namespaces().
		Create(ctx, ns, metav1.CreateOptions{})

	return err
}
