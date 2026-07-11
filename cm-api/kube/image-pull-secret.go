package kube

import (
	"cm-api/dto"
	"context"
	"encoding/base64"
	"encoding/json"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateOrUpdateImagePullSecret(
	ctx context.Context,
	req dto.ImagePullSecretRequest,
) error {

	auth := base64.StdEncoding.EncodeToString(
		[]byte(req.Username + ":" + req.Password),
	)

	dockerConfig := map[string]any{
		"auths": map[string]any{
			req.Registry: map[string]string{
				"username": req.Username,
				"password": req.Password,
				"auth":     auth,
			},
		},
	}

	dockerConfigJSON, err := json.Marshal(dockerConfig)
	if err != nil {
		return err
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.Name,
			Namespace: req.Namespace,
		},
		Type: corev1.SecretTypeDockerConfigJson,
		Data: map[string][]byte{
			corev1.DockerConfigJsonKey: dockerConfigJSON,
		},
	}

	secretsClient := c.KubeClient.CoreV1().Secrets(req.Namespace)

	// create or update
	existing, err := secretsClient.Get(ctx, req.Name, metav1.GetOptions{})
	if err == nil {
		secret.ResourceVersion = existing.ResourceVersion
		_, err = secretsClient.Update(ctx, secret, metav1.UpdateOptions{})
		return err
	}

	if apierrors.IsNotFound(err) {
		_, err = secretsClient.Create(ctx, secret, metav1.CreateOptions{})
		return err
	}

	return err
}
