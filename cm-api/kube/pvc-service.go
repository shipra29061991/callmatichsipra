package kube

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateOrUpdatePersistentVolumeClaim(
	ctx context.Context,
	pvc *corev1.PersistentVolumeClaim,
) (*corev1.PersistentVolumeClaim, error) {
	claims := c.KubeClient.CoreV1().PersistentVolumeClaims(pvc.Namespace)

	existing, err := claims.Get(ctx, pvc.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	if apierrors.IsNotFound(err) {
		return claims.Create(ctx, pvc, metav1.CreateOptions{})
	}

	existing.Labels = pvc.Labels
	existing.Annotations = pvc.Annotations
	existing.Spec.Resources = pvc.Spec.Resources
	existing.Spec.AccessModes = pvc.Spec.AccessModes
	existing.Spec.StorageClassName = pvc.Spec.StorageClassName

	return claims.Update(ctx, existing, metav1.UpdateOptions{})
}
