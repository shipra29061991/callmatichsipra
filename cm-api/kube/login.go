package kube

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) EnsureAuthCredConfigMap(
	ctx context.Context,
	namespace string,
) (string, bool, error) {

	const cmName = "auth-cred"

	cm, err := c.KubeClient.
		CoreV1().
		ConfigMaps(namespace).
		Get(ctx, cmName, metav1.GetOptions{})

	// ✅ ConfigMap exists
	if err == nil {
		password, ok := cm.Data["password"]
		if !ok {
			return "", false, fmt.Errorf(
				"configmap %s exists but key 'password' not found",
				cmName,
			)
		}
		return password, false, nil
	}

	// ❌ Error other than NotFound
	if !apierrors.IsNotFound(err) {
		return "", false, err
	}

	// 🚀 ConfigMap does NOT exist → create it
	newCm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name: cmName,
		},
		Data: map[string]string{
			"username": "admin",
			"password": "admin",
		},
	}

	_, err = c.KubeClient.
		CoreV1().
		ConfigMaps(namespace).
		Create(ctx, newCm, metav1.CreateOptions{})

	if err != nil {
		return "", false, err
	}

	return "admin", true, nil
}

func (c *CmClient) CheckAuthCredConfigMap(
	ctx context.Context,
	namespace string,
) (bool, error) {
	const cmName = "auth-cred"

	_, err := c.KubeClient.
		CoreV1().
		ConfigMaps(namespace).
		Get(ctx, cmName, metav1.GetOptions{})

	if err == nil {
		return true, nil
	}

	return false, err

}

func (c *CmClient) UpdateAuthCredPassword(
	ctx context.Context,
	namespace string,
	newPassword string,
) error {

	const cmName = "auth-cred"

	cm, err := c.KubeClient.
		CoreV1().
		ConfigMaps(namespace).
		Get(ctx, cmName, metav1.GetOptions{})
	if err != nil {
		return err
	}

	// Ensure Data map exists
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}

	cm.Data["password"] = newPassword

	_, err = c.KubeClient.
		CoreV1().
		ConfigMaps(namespace).
		Update(ctx, cm, metav1.UpdateOptions{})

	return err
}
