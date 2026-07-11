package kube

import (
	"cm-api/dto"
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateOrUpdateBuildConfigMap(
	ctx context.Context,
	req dto.BuilderConfigMap,
	configmapName string,
	namespace string,
) error {

	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configmapName,
			Namespace: namespace,
		},
		Data: map[string]string{
			"ECR_REPO":       req.ECRRepo,
			"ECR_REGISTRY":   req.ECRRegistry,
			"repo_url":       req.RepoURL,
			"commit":         req.Commit,
			"branch":         req.Branch,
			"git_token":      req.GitToken,
			"repo_ref":       req.RepoRef,
			"build_cmd":      req.BuildCmd,
			"run_cmd":        req.RunCmd,
			"container_type": req.ContainerType,
			"GIT_KEY_NAME":   req.GitKeyName,
			"name":           req.Name,
			"IMAGE_TAG":      req.ImageTag,
			"BUILDER_KEY":    req.BuilderKey,
			"dockerfile":     req.DockerFile,
		},
	}

	_, err := c.KubeClient.
		CoreV1().
		ConfigMaps(namespace).
		Create(ctx, cm, metav1.CreateOptions{})

	if err != nil {
		if apierrors.IsAlreadyExists(err) {
			_, updateErr := c.KubeClient.
				CoreV1().
				ConfigMaps(namespace).
				Update(ctx, cm, metav1.UpdateOptions{})
			return updateErr
		}
		return err
	}

	return nil
}
