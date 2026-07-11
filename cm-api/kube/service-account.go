package kube

import (
	"cm-api/dto"
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateOrUpdateServiceAccount(
	ctx context.Context,
	dto dto.ServiceAccountDTO,
) (*corev1.ServiceAccount, bool, error) {

	saClient := c.KubeClient.CoreV1().ServiceAccounts(dto.Namespace)

	desired := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:   dto.Name,
			Labels: dto.Labels,
		},
		AutomountServiceAccountToken: dto.AutomountServiceAccountToken,
	}

	existing, err := saClient.Get(ctx, dto.Name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			created, err := saClient.Create(ctx, desired, metav1.CreateOptions{})
			if err != nil {
				return nil, false, err
			}
			return created, true, nil
		}
		return nil, false, err
	}

	// Update only if something changed
	changed := false

	if !mapsEqual(existing.Labels, desired.Labels) {
		existing.Labels = desired.Labels
		changed = true
	}

	if existing.AutomountServiceAccountToken == nil ||
		desired.AutomountServiceAccountToken == nil ||
		*existing.AutomountServiceAccountToken != *desired.AutomountServiceAccountToken {
		existing.AutomountServiceAccountToken = desired.AutomountServiceAccountToken
		changed = true
	}

	if !changed {
		return existing, false, nil
	}

	updated, err := saClient.Update(ctx, existing, metav1.UpdateOptions{})
	if err != nil {
		return nil, false, err
	}

	return updated, true, nil
}
