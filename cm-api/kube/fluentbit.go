package kube

import (
	"cm-api/dto"
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const (
	defaultFluentBitContainerName = "fluent-bit"
	defaultFluentBitConfigName    = "fluent-bit.conf"
	defaultFluentBitMountPath     = "/fluent-bit/etc"
	defaultFluentBitForwardListen = "0.0.0.0"
	defaultFluentBitForwardPort   = "24224"
	fluentdURLEnvVar              = "fluentd_url"
	fluentdPortEnvVar             = "fluentd_port"
)

type FluentBitServiceValues struct {
	Name           string
	Namespace      string
	Labels         map[string]string
	SelectorLabels map[string]string
	Port           int32
	TargetPort     int32
	PortName       string
}

func (c *CmClient) CreateOrUpdateFluentBitDeployment(
	ctx context.Context,
	req dto.FluentBitDeploymentValues,
) (*appsv1.Deployment, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("fluent-bit deployment name is required")
	}
	if req.Namespace == "" {
		return nil, fmt.Errorf("fluent-bit deployment namespace is required")
	}
	if req.ImageRepository == "" {
		return nil, fmt.Errorf("fluent-bit image repository is required")
	}

	if req.ContainerName == "" {
		req.ContainerName = defaultFluentBitContainerName
	}
	if req.ConfigMapName == "" {
		req.ConfigMapName = fluentBitConfigMapName(req.Name)
	}
	if req.Replicas == 0 {
		req.Replicas = 1
	}
	if req.ImagePullPolicy == "" {
		req.ImagePullPolicy = string(corev1.PullIfNotPresent)
	}

	if _, err := c.createOrUpdateFluentBitConfigMap(ctx, req); err != nil {
		logger.Error("failed to build fluent-bit configmap", "deployment", req.Name, "namespace", req.Namespace, "error", err)
		return nil, err
	}

	deployments := c.KubeClient.AppsV1().Deployments(req.Namespace)
	existing, err := deployments.Get(ctx, req.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	desired := buildFluentBitDeployment(req)

	if apierrors.IsNotFound(err) {
		return deployments.Create(ctx, desired, metav1.CreateOptions{})
	}

	existing.Labels = desired.Labels
	existing.Annotations = desired.Annotations
	existing.Spec = desired.Spec

	return deployments.Update(ctx, existing, metav1.UpdateOptions{})
}

func (c *CmClient) DeleteFluentBitDeployment(
	ctx context.Context,
	req dto.FluentBitDeploymentValues,
) error {
	if req.Namespace == "" {
		return fmt.Errorf("fluent-bit deployment namespace is required")
	}
	if req.Name == "" {
		return fmt.Errorf("fluent-bit deployment name is required")
	}

	if req.ConfigMapName == "" {
		req.ConfigMapName = fluentBitConfigMapName(req.Name)
	}

	if err := c.KubeClient.AppsV1().
		Deployments(req.Namespace).
		Delete(ctx, req.Name, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to delete fluent-bit deployment %s/%s: %w", req.Namespace, req.Name, err)
	}

	if err := c.KubeClient.CoreV1().
		ConfigMaps(req.Namespace).
		Delete(ctx, req.ConfigMapName, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to delete fluent-bit configmap %s/%s: %w", req.Namespace, req.ConfigMapName, err)
	}

	return nil
}

func (c *CmClient) CreateOrUpdateFluentBitService(
	ctx context.Context,
	req FluentBitServiceValues,
) (*corev1.Service, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("fluent-bit service name is required")
	}
	if req.Namespace == "" {
		return nil, fmt.Errorf("fluent-bit service namespace is required")
	}
	if req.Port == 0 {
		req.Port = 24224
	}
	if req.TargetPort == 0 {
		req.TargetPort = req.Port
	}
	if req.PortName == "" {
		req.PortName = "forward"
	}
	if len(req.SelectorLabels) == 0 {
		req.SelectorLabels = map[string]string{
			"app.kubernetes.io/name":     req.Name,
			"app.kubernetes.io/instance": req.Name,
		}
	}
	if len(req.Labels) == 0 {
		req.Labels = req.SelectorLabels
	}

	services := c.KubeClient.CoreV1().Services(req.Namespace)
	existing, err := services.Get(ctx, req.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	desired := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.Name,
			Namespace: req.Namespace,
			Labels:    req.Labels,
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: req.SelectorLabels,
			Ports: []corev1.ServicePort{
				{
					Name:       req.PortName,
					Port:       req.Port,
					TargetPort: intstrFromInt(int(req.TargetPort)),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}

	if apierrors.IsNotFound(err) {
		return services.Create(ctx, desired, metav1.CreateOptions{})
	}

	existing.Labels = desired.Labels
	existing.Spec.Selector = desired.Spec.Selector
	existing.Spec.Ports = desired.Spec.Ports
	existing.Spec.Type = desired.Spec.Type

	return services.Update(ctx, existing, metav1.UpdateOptions{})
}

func (c *CmClient) DeleteFluentBitService(ctx context.Context, namespace string, name string) error {
	if namespace == "" {
		return fmt.Errorf("fluent-bit service namespace is required")
	}
	if name == "" {
		return fmt.Errorf("fluent-bit service name is required")
	}

	if err := c.KubeClient.CoreV1().
		Services(namespace).
		Delete(ctx, name, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to delete fluent-bit service %s/%s: %w", namespace, name, err)
	}

	return nil
}

func (c *CmClient) WaitForFluentBitDeploymentReady(
	ctx context.Context,
	namespace string,
	name string,
	timeout time.Duration,
) error {
	if namespace == "" {
		return fmt.Errorf("fluent-bit deployment namespace is required")
	}
	if name == "" {
		return fmt.Errorf("fluent-bit deployment name is required")
	}
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		deployment, err := c.KubeClient.AppsV1().
			Deployments(namespace).
			Get(waitCtx, name, metav1.GetOptions{})
		if err != nil {
			return err
		}

		desired := int32(1)
		if deployment.Spec.Replicas != nil {
			desired = *deployment.Spec.Replicas
		}
		if deployment.Status.ObservedGeneration >= deployment.Generation &&
			deployment.Status.ReadyReplicas >= desired &&
			deployment.Status.AvailableReplicas >= desired {
			return nil
		}

		select {
		case <-waitCtx.Done():
			return fmt.Errorf("timed out waiting for fluent-bit deployment %s/%s to be ready", namespace, name)
		case <-ticker.C:
		}
	}
}

func (c *CmClient) createOrUpdateFluentBitConfigMap(
	ctx context.Context,
	req dto.FluentBitDeploymentValues,
) (*corev1.ConfigMap, error) {
	cmName := req.ConfigMapName
	if cmName == "" {
		cmName = fluentBitConfigMapName(req.Name)
	}

	data, err := buildFluentBitConfigData(req)
	if err != nil {
		return nil, err
	}

	cmClient := c.KubeClient.CoreV1().ConfigMaps(req.Namespace)
	existing, err := cmClient.Get(ctx, cmName, metav1.GetOptions{})
	if err == nil {
		labelsChanged := false
		if req.Labels != nil {
			if existing.Labels == nil {
				existing.Labels = map[string]string{}
			}
			for k, v := range req.Labels {
				if existing.Labels[k] != v {
					existing.Labels[k] = v
					labelsChanged = true
				}
			}
		}

		annotationsChanged := false
		if req.Annotations != nil {
			if existing.Annotations == nil {
				existing.Annotations = map[string]string{}
			}
			for k, v := range req.Annotations {
				if existing.Annotations[k] != v {
					existing.Annotations[k] = v
					annotationsChanged = true
				}
			}
		}

		if mapsEqual(existing.Data, data) && !labelsChanged && !annotationsChanged {
			return existing, nil
		}

		existing.Data = data
		updated, updateErr := cmClient.Update(ctx, existing, metav1.UpdateOptions{})
		return updated, updateErr
	}

	if !apierrors.IsNotFound(err) {
		return nil, err
	}

	created, createErr := cmClient.Create(ctx, &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:        cmName,
			Namespace:   req.Namespace,
			Labels:      req.Labels,
			Annotations: req.Annotations,
		},
		Data: data,
	}, metav1.CreateOptions{})

	return created, createErr
}

func buildFluentBitDeployment(req dto.FluentBitDeploymentValues) *appsv1.Deployment {
	labels := req.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	if len(labels) == 0 {
		labels = map[string]string{
			"app.kubernetes.io/name":     req.Name,
			"app.kubernetes.io/instance": req.Name,
		}
	}

	selectorLabels := req.SelectorLabels
	if len(selectorLabels) == 0 {
		selectorLabels = map[string]string{
			"app.kubernetes.io/name":     req.Name,
			"app.kubernetes.io/instance": req.Name,
		}
	}

	container := corev1.Container{
		Name:            req.ContainerName,
		Image:           req.ImageRepository,
		ImagePullPolicy: corev1.PullPolicy(req.ImagePullPolicy),
		Command:         []string{"/fluent-bit/bin/fluent-bit"},
		Args:            []string{"-c", fmt.Sprintf("%s/%s", defaultFluentBitMountPath, defaultFluentBitConfigName)},
		VolumeMounts: []corev1.VolumeMount{
			{
				Name:      "fluent-bit-config",
				MountPath: defaultFluentBitMountPath,
				ReadOnly:  true,
			},
		},
		Resources: resourceRequirementsOrDefault(req.Resources),
	}

	if len(req.ExtraVolumeMounts) > 0 {
		container.VolumeMounts = append(container.VolumeMounts, req.ExtraVolumeMounts...)
	}

	podSpec := corev1.PodSpec{
		ServiceAccountName: req.ServiceAccountName,
		Containers:         []corev1.Container{container},
		Volumes: []corev1.Volume{
			{
				Name: "fluent-bit-config",
				VolumeSource: corev1.VolumeSource{
					ConfigMap: &corev1.ConfigMapVolumeSource{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: req.ConfigMapName,
						},
					},
				},
			},
		},
		NodeSelector: req.NodeSelector,
	}

	if req.ImagePullSecret != "" {
		podSpec.ImagePullSecrets = []corev1.LocalObjectReference{{Name: req.ImagePullSecret}}
	}

	if len(req.Tolerations) > 0 {
		podSpec.Tolerations = make([]corev1.Toleration, 0, len(req.Tolerations))
		for _, t := range req.Tolerations {
			podSpec.Tolerations = append(podSpec.Tolerations, corev1.Toleration{
				Key:      t.Key,
				Operator: corev1.TolerationOperator(t.Operator),
				Value:    t.Value,
				Effect:   corev1.TaintEffect(t.Effect),
			})
		}
	}

	if len(req.ExtraVolumes) > 0 {
		podSpec.Volumes = append(podSpec.Volumes, req.ExtraVolumes...)
	}

	if req.Affinity != nil {
		if affinity, ok := req.Affinity.(*corev1.Affinity); ok {
			podSpec.Affinity = affinity
		}
	}

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:        req.Name,
			Namespace:   req.Namespace,
			Labels:      labels,
			Annotations: req.Annotations,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: Ptr(req.Replicas),
			Selector: &metav1.LabelSelector{
				MatchLabels: selectorLabels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: podSpec,
			},
		},
	}
}

func buildFluentBitConfigData(req dto.FluentBitDeploymentValues) (map[string]string, error) {
	config, err := renderFluentBitConfig(req)
	if err != nil {
		return nil, err
	}

	data := map[string]string{
		defaultFluentBitConfigName: config,
	}

	for name, contents := range req.Config.ExtraFiles {
		if name == "" || name == defaultFluentBitConfigName {
			continue
		}
		data[name] = contents
	}

	return data, nil
}

func renderFluentBitConfig(req dto.FluentBitDeploymentValues) (string, error) {
	var b strings.Builder

	service := req.Config.Service
	if len(service) == 0 {
		service = map[string]string{
			"Flush":     "1",
			"Daemon":    "Off",
			"Log_Level": "info",
		}
	}

	if err := writeFluentBitSection(&b, "SERVICE", "", service); err != nil {
		return "", err
	}

	inputs := req.Config.Inputs
	if len(inputs) == 0 {
		inputs = []dto.FluentBitSection{
			{
				Name: "forward",
				Options: map[string]string{
					"Listen": fluentBitForwardListen(),
					"Port":   fluentBitForwardPort(),
				},
			},
		}
	}

	for _, section := range inputs {
		if err := writeFluentBitSection(&b, "INPUT", section.Name, section.Options); err != nil {
			return "", err
		}
	}

	if err := writeFluentBitLogFieldFilter(&b, fluentBitLogFields(req)); err != nil {
		return "", err
	}

	for _, section := range req.Config.Filters {
		if err := writeFluentBitSection(&b, "FILTER", section.Name, section.Options); err != nil {
			return "", err
		}
	}

	outputs := req.Config.Outputs
	if len(outputs) == 0 {
		return "", fmt.Errorf("fluent-bit config requires at least one output section")
	}

	for _, section := range outputs {
		if err := writeFluentBitSection(&b, "OUTPUT", section.Name, section.Options); err != nil {
			return "", err
		}
	}

	return b.String(), nil
}

func fluentBitForwardListen() string {
	return envOrDefault(fluentdURLEnvVar, defaultFluentBitForwardListen)
}

func fluentBitForwardPort() string {
	return envOrDefault(fluentdPortEnvVar, defaultFluentBitForwardPort)
}

func fluentBitLogFields(req dto.FluentBitDeploymentValues) map[string]string {
	fields := defaultFluentBitLogFields(req)
	for key, value := range req.Config.LogFields {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || value == "" {
			continue
		}
		fields[key] = value
	}
	return fields
}

func defaultFluentBitLogFields(req dto.FluentBitDeploymentValues) map[string]string {
	labels := req.Labels
	fields := map[string]string{}

	addField(fields, "app", firstNonEmptyString(
		labels[ServiceNameLabel],
		labels[CmAppNameLabel],
		labels[DeploymentNameLabel],
		req.Name,
	))
	addField(fields, "app_instance", labels[CmAppInstanceLabel])
	addField(fields, "namespace", firstNonEmptyString(labels[NamespaceLabel], req.Namespace))
	addField(fields, "service_id", labels[ServiceIdLabel])
	addField(fields, "deployment", firstNonEmptyString(labels[DeploymentNameLabel], req.Name))
	addField(fields, "container", firstNonEmptyString(req.ContainerName, defaultFluentBitContainerName))

	return fields
}

func addField(fields map[string]string, key string, value string) {
	if key == "" || value == "" {
		return
	}
	fields[key] = value
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func envOrDefault(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func writeFluentBitLogFieldFilter(b *strings.Builder, fields map[string]string) error {
	cleanFields := map[string]string{}
	keys := make([]string, 0, len(fields))
	for key, value := range fields {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || value == "" {
			continue
		}
		if _, exists := cleanFields[key]; !exists {
			keys = append(keys, key)
		}
		cleanFields[key] = value
	}
	sort.Strings(keys)

	if len(keys) == 0 {
		return nil
	}

	b.WriteString("[FILTER]\n")
	b.WriteString("    Name record_modifier\n")
	b.WriteString("    Match *\n")
	for _, key := range keys {
		b.WriteString("    Record ")
		b.WriteString(key)
		b.WriteString(" ")
		b.WriteString(cleanFields[key])
		b.WriteString("\n")
	}
	b.WriteString("\n")

	return nil
}

func writeFluentBitSection(
	b *strings.Builder,
	header string,
	name string,
	options map[string]string,
) error {
	if name == "" && header != "SERVICE" {
		return fmt.Errorf("fluent-bit %s section name is required", strings.ToLower(header))
	}

	b.WriteString("[")
	b.WriteString(header)
	b.WriteString("]\n")

	if header != "SERVICE" {
		b.WriteString("    Name ")
		b.WriteString(name)
		b.WriteString("\n")
	}

	keys := make([]string, 0, len(options))
	for k := range options {
		if k == "" || k == "Name" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		value := options[key]
		if value == "" {
			continue
		}
		b.WriteString("    ")
		b.WriteString(key)
		b.WriteString(" ")
		b.WriteString(value)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	return nil
}

func fluentBitConfigMapName(deploymentName string) string {
	return fmt.Sprintf("%s-fluent-bit-config", deploymentName)
}

func resourceRequirementsOrDefault(req dto.ResourceValues) corev1.ResourceRequirements {
	defaults := dto.ResourceValues{
		Requests: dto.ResourceSpec{
			CPU:    "10m",
			Memory: "32Mi",
		},
		Limits: dto.ResourceSpec{
			CPU:    "100m",
			Memory: "128Mi",
		},
	}

	if req.Requests.CPU == "" {
		req.Requests.CPU = defaults.Requests.CPU
	}
	if req.Requests.Memory == "" {
		req.Requests.Memory = defaults.Requests.Memory
	}
	if req.Limits.CPU == "" {
		req.Limits.CPU = defaults.Limits.CPU
	}
	if req.Limits.Memory == "" {
		req.Limits.Memory = defaults.Limits.Memory
	}

	return corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    mustParseQuantity(req.Requests.CPU),
			corev1.ResourceMemory: mustParseQuantity(req.Requests.Memory),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    mustParseQuantity(req.Limits.CPU),
			corev1.ResourceMemory: mustParseQuantity(req.Limits.Memory),
		},
	}
}

func mustParseQuantity(v string) resource.Quantity {
	return resource.MustParse(v)
}

func intstrFromInt(v int) intstr.IntOrString {
	return intstr.FromInt32(int32(v))
}
