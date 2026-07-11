package kube

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateSecret(
	ctx context.Context,
	namespace string,
	name string,
	data map[string]string,
	labels map[string]string,
) error {

	secretData := make(map[string][]byte)
	for k, v := range data {
		secretData[k] = []byte(v)
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    labels,
		},
		Type: corev1.SecretTypeOpaque,
		Data: secretData,
	}

	_, err := c.KubeClient.CoreV1().
		Secrets(namespace).
		Create(ctx, secret, metav1.CreateOptions{})

	if err != nil {
		return fmt.Errorf("failed to create secret %s: %w", name, err)
	}

	return nil
}

func (c *CmClient) DeleteSecret(
	ctx context.Context,
	namespace string,
	name string,
) error {

	err := c.KubeClient.CoreV1().
		Secrets(namespace).
		Delete(ctx, name, metav1.DeleteOptions{})

	if err != nil {
		return fmt.Errorf("failed to delete secret %s: %w", name, err)
	}

	return nil
}

func (c *CmClient) CreateOrUpdateSecret(
	ctx context.Context,
	namespace string,
	name string,
	data map[string]string,
	labels map[string]string,
) error {

	secretData := make(map[string][]byte)
	for k, v := range data {
		secretData[k] = []byte(v)
	}

	existing, err := c.KubeClient.CoreV1().
		Secrets(namespace).
		Get(ctx, name, metav1.GetOptions{})

	if err != nil {
		if errors.IsNotFound(err) {
			return c.CreateSecret(ctx, namespace, name, data, labels)
		}
		return err
	}

	existing.Data = secretData
	existing.Labels = labels

	_, err = c.KubeClient.CoreV1().
		Secrets(namespace).
		Update(ctx, existing, metav1.UpdateOptions{})

	return err
}

func (c *CmClient) GetSecretsByLabels(
	ctx context.Context,
	namespace string,
	labels map[string]string,
) ([]corev1.Secret, error) {

	// Convert labels map into label selector
	selector := metav1.LabelSelector{
		MatchLabels: labels,
	}

	labelSelector, err := metav1.LabelSelectorAsSelector(&selector)
	if err != nil {
		return []corev1.Secret{}, err
	}

	list, err := c.KubeClient.
		CoreV1().
		Secrets(namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: labelSelector.String(),
		})
	if err != nil {
		return []corev1.Secret{}, err
	}

	// Always return empty slice instead of nil
	if list == nil || len(list.Items) == 0 {
		return []corev1.Secret{}, nil
	}

	return list.Items, nil

}
