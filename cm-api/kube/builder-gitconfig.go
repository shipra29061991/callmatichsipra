package kube

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CreatePrivateKeyConfigMap creates a ConfigMap containing an SSH private key
// func (c *CmClient) CreateOrUpdatePrivateKeyConfigMap(
// 	ctx context.Context,
// 	privateKey string,
// 	buildJobName string,
// ) error {

// 	cmClient := c.KubeClient.CoreV1().ConfigMaps(CmNamespace)

// 	cm, err := cmClient.Get(ctx, buildJobName, metav1.GetOptions{})
// 	if err == nil {
// 		cm.Data["id_rsa"] = privateKey
// 		_, err = cmClient.Update(ctx, cm, metav1.UpdateOptions{})
// 		return err
// 	}

// 	configMap := &corev1.ConfigMap{
// 		ObjectMeta: metav1.ObjectMeta{
// 			Name:      buildJobName,
// 			Namespace: CmNamespace,
// 		},
// 		Data: map[string]string{
// 			"id_rsa": privateKey,
// 		},
// 	}

// 	_, err = cmClient.Create(ctx, configMap, metav1.CreateOptions{})
// 	return err
// }

func (c *CmClient) CreateOrUpdatePrivateKeyConfigMap(
	ctx context.Context,
	privateKey string,
	buildJobName string,
	namespace string,
) error {

	secretClient := c.KubeClient.CoreV1().Secrets(CmNamespace)

	secret, err := secretClient.Get(ctx, buildJobName, metav1.GetOptions{})
	if err == nil {
		if secret.StringData == nil {
			secret.StringData = make(map[string]string)
		}
		secret.StringData["id_rsa"] = privateKey

		_, err = secretClient.Update(ctx, secret, metav1.UpdateOptions{})
		return err
	}

	newSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      buildJobName,
			Namespace: namespace,
		},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"id_rsa": privateKey,
		},
	}

	_, err = secretClient.Create(ctx, newSecret, metav1.CreateOptions{})
	return err
}

func (c *CmClient) CreateOrUpdateGitCredentialSecret(
	ctx context.Context,
	credential string,
	buildJobName string,
	namespace string,
	keyName string,
) error {
	secretClient := c.KubeClient.CoreV1().Secrets(namespace)

	secret, err := secretClient.Get(ctx, buildJobName, metav1.GetOptions{})
	if err == nil {
		if secret.StringData == nil {
			secret.StringData = make(map[string]string)
		}
		secret.StringData[keyName] = credential

		_, err = secretClient.Update(ctx, secret, metav1.UpdateOptions{})
		return err
	}

	newSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      buildJobName,
			Namespace: namespace,
		},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			keyName: credential,
		},
	}

	_, err = secretClient.Create(ctx, newSecret, metav1.CreateOptions{})
	return err
}
