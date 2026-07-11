package kube

import (
	"cm-api/models"
	"context"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateOrUpdateServiceEnvMap(
	ctx context.Context,
	namespace string,
	name string,
	envs []models.EnvironmentVariable,
	labels map[string]string,
) (*corev1.ConfigMap, bool, error) {

	desiredData := envVarsToData(envs)
	cmClient := c.KubeClient.CoreV1().ConfigMaps(namespace)

	existing, err := cmClient.Get(ctx, name, metav1.GetOptions{})
	if err == nil {
		// UPDATE path
		dataChanged := !mapsEqual(existing.Data, desiredData)

		labelsChanged := false
		if labels != nil {
			if existing.Labels == nil {
				existing.Labels = map[string]string{}
			}
			for k, v := range labels {
				if existing.Labels[k] != v {
					existing.Labels[k] = v
					labelsChanged = true
				}
			}
		}

		if !dataChanged && !labelsChanged {
			// Nothing changed → no API call
			return existing, false, nil
		}

		existing.Data = desiredData
		res, err := cmClient.Update(ctx, existing, metav1.UpdateOptions{})
		return res, true, err
	}

	if !apierrors.IsNotFound(err) {
		return nil, false, err
	}

	// CREATE path
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    labels,
		},
		Data: desiredData,
	}

	res, err := cmClient.Create(ctx, cm, metav1.CreateOptions{})
	return res, true, err
}

func (c *CmClient) CreateOrUpdateServiceEnvFile(
	ctx context.Context,
	namespace string,
	name string,
	envs []models.EnvironmentVariable,
	labels map[string]string,
) (*corev1.ConfigMap, bool, error) {

	envFile := envVarsToEnvFile(envs)

	desiredData := map[string]string{
		"env": envFile,
	}

	cmClient := c.KubeClient.CoreV1().ConfigMaps(namespace)

	existing, err := cmClient.Get(ctx, name, metav1.GetOptions{})
	if err == nil {

		dataChanged := !mapsEqual(existing.Data, desiredData)

		labelsChanged := false
		if labels != nil {
			if existing.Labels == nil {
				existing.Labels = map[string]string{}
			}
			for k, v := range labels {
				if existing.Labels[k] != v {
					existing.Labels[k] = v
					labelsChanged = true
				}
			}
		}

		if !dataChanged && !labelsChanged {
			return existing, false, nil
		}

		existing.Data = desiredData
		res, err := cmClient.Update(ctx, existing, metav1.UpdateOptions{})
		return res, true, err
	}

	if !apierrors.IsNotFound(err) {
		return nil, false, err
	}

	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    labels,
		},
		Data: desiredData,
	}

	res, err := cmClient.Create(ctx, cm, metav1.CreateOptions{})
	return res, true, err
}

func envVarsToEnvFile(envs []models.EnvironmentVariable) string {
	var b strings.Builder

	for _, e := range envs {
		b.WriteString(e.Key)
		b.WriteString("=")
		b.WriteString(e.Value)
		b.WriteString("\n")
	}

	return b.String()
}

func envVarsToData(envs []models.EnvironmentVariable) map[string]string {
	data := make(map[string]string, len(envs))
	for _, e := range envs {
		if e.Key == "" {
			continue
		}
		data[e.Key] = e.Value
	}
	return data
}
