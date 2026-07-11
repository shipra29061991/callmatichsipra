package kube

import (
	"cm-api/dto"
	"cm-api/utils"
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func (c *CmClient) CreateOrUpdateDeployment(
	ctx context.Context,
	req dto.DeploymentValues,

) (*appsv1.Deployment, error) {

	deployments := c.KubeClient.AppsV1().Deployments(req.Namespace)

	existing, err := deployments.Get(ctx, req.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	desired := c.buildDeployment(req)

	// CREATE
	if apierrors.IsNotFound(err) {
		return deployments.Create(ctx, desired, metav1.CreateOptions{})
	}

	// UPDATE
	existing.Labels = desired.Labels
	existing.Annotations = desired.Annotations
	existing.Spec = desired.Spec

	return deployments.Update(ctx, existing, metav1.UpdateOptions{})
}

func (c *CmClient) buildDeployment(req dto.DeploymentValues) *appsv1.Deployment {
	podSpec := c.buildPodSpec(
		req.ContainerName,
		req.ImageRepository,
		req.ImagePullPolicy,
		req.ImagePullSecret,
		req.ContainerPort,
		req.EnvConfigMap,
		req.ServiceAccountName,
		req.Resources,
		req.LivenessProbe,
		req.ReadinessProbe,
		req.NodeSelector,
		req.Secrets,
		req.PortName,
		req.Command,
		req.Args,
		req.ExtraVolumes,
		req.ExtraVolumeMounts,
	)

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:        req.Name,
			Namespace:   req.Namespace,
			Labels:      req.Labels,
			Annotations: req.Annotations,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: Ptr(req.Replicas),
			Selector: &metav1.LabelSelector{
				MatchLabels: req.SelectorLabels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: req.Labels,
				},
				Spec: podSpec,
			},
		},
	}
}

func (c *CmClient) buildPodSpec(
	containerName string,
	imageRepository string,
	imagePullPolicy string,
	imagePullSecret string,
	containerPort int32,
	envConfigMap string,
	serviceAccountName string,
	resources dto.ResourceValues,
	livenessProbe *dto.HTTPProbe,
	readinessProbe *dto.HTTPProbe,
	nodeSelector map[string]string,
	secrets []corev1.Secret,
	portName string,
	command []string,
	args []string,
	extraVolumes []corev1.Volume,
	extraVolumeMounts []corev1.VolumeMount,
) corev1.PodSpec {
	if portName == "" {
		portName = "http"
	}

	container := corev1.Container{
		Name:            containerName,
		Image:           imageRepository,
		ImagePullPolicy: corev1.PullPolicy(imagePullPolicy),
		Ports: []corev1.ContainerPort{
			{
				Name:          portName,
				ContainerPort: containerPort,
			},
		},
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(resources.Requests.CPU),
				corev1.ResourceMemory: resource.MustParse(resources.Requests.Memory),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(resources.Limits.CPU),
				corev1.ResourceMemory: resource.MustParse(resources.Limits.Memory),
			},
		},
		VolumeMounts: []corev1.VolumeMount{},
	}

	if len(command) > 0 {
		container.Command = command
	}

	if len(args) > 0 {
		container.Args = args
	}

	if envConfigMap != "" {
		container.EnvFrom = []corev1.EnvFromSource{
			{
				ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: envConfigMap,
					},
				},
			},
		}
	}

	if livenessProbe != nil {
		container.LivenessProbe = httpProbe(livenessProbe)
	}

	if readinessProbe != nil {
		container.ReadinessProbe = httpProbe(readinessProbe)
	}

	podSpec := corev1.PodSpec{
		ServiceAccountName: serviceAccountName,
		NodeSelector:       nodeSelector,
	}

	if imagePullSecret != "" {
		podSpec.ImagePullSecrets = []corev1.LocalObjectReference{
			{Name: imagePullSecret},
		}
	}

	if len(extraVolumes) > 0 {
		podSpec.Volumes = append(podSpec.Volumes, extraVolumes...)
	}

	if len(extraVolumeMounts) > 0 {
		container.VolumeMounts = append(container.VolumeMounts, extraVolumeMounts...)
	}

	container, podSpec = c.AddSecretVolumeMounts(container, podSpec, secrets)
	podSpec.Containers = []corev1.Container{container}
	return podSpec
}

func (c *CmClient) CreateOrUpdateCronJob(ctx context.Context, req dto.CronJobValues) (*batchv1.CronJob, error) {
	cronJobs := c.KubeClient.BatchV1().CronJobs(req.Namespace)
	existing, err := cronJobs.Get(ctx, req.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	podSpec := c.buildPodSpec(
		req.ContainerName,
		req.ImageRepository,
		req.ImagePullPolicy,
		req.ImagePullSecret,
		req.ContainerPort,
		req.EnvConfigMap,
		req.ServiceAccountName,
		req.Resources,
		req.LivenessProbe,
		req.ReadinessProbe,
		req.NodeSelector,
		req.Secrets,
		"http",
		nil,
		nil,
		nil,
		nil,
	)

	desired := &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{
			Name:        req.Name,
			Namespace:   req.Namespace,
			Labels:      req.Labels,
			Annotations: req.Annotations,
		},
		Spec: batchv1.CronJobSpec{
			Schedule:                   req.Schedule,
			ConcurrencyPolicy:          batchv1.ConcurrencyPolicy(req.ConcurrencyPolicy),
			SuccessfulJobsHistoryLimit: Ptr(int32(1)),
			FailedJobsHistoryLimit:     Ptr(int32(1)),
			JobTemplate: batchv1.JobTemplateSpec{
				Spec: batchv1.JobSpec{
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{Labels: req.Labels},
						Spec:       podSpec,
					},
				},
			},
		},
	}

	if apierrors.IsNotFound(err) {
		return cronJobs.Create(ctx, desired, metav1.CreateOptions{})
	}

	existing.Labels = desired.Labels
	existing.Annotations = desired.Annotations
	existing.Spec = desired.Spec
	return cronJobs.Update(ctx, existing, metav1.UpdateOptions{})
}

func (c *CmClient) AddSecretVolumeMounts(
	container corev1.Container,
	podSpec corev1.PodSpec,
	secrets []corev1.Secret,
) (corev1.Container, corev1.PodSpec) {

	for i, s := range secrets {

		filename := utils.RemovePrefixS(s.Labels[CmSecretFilenameLabel])

		volumeName := utils.SanitizeK8sName(fmt.Sprintf("secret-volume-%s-%d", utils.SanitizeK8sName(filename), i))

		// Create Volume
		volume := corev1.Volume{
			Name: volumeName,
			VolumeSource: corev1.VolumeSource{
				Secret: &corev1.SecretVolumeSource{
					SecretName: utils.SanitizeK8sName(fmt.Sprintf("mountsecrets%s", filename)),
					Items: []corev1.KeyToPath{
						{
							Key:  filename,                    // key in secret
							Path: fmt.Sprintf("%s", filename), // filename inside mount
						},
					},
				},
			},
		}

		// Append volume to pod
		podSpec.Volumes = append(podSpec.Volumes, volume)

		// Create VolumeMount
		volumeMount := corev1.VolumeMount{
			Name:      volumeName,
			MountPath: fmt.Sprintf("/etc/secrets/%s", filename), // e.g. /app/keys/id_rsa
			ReadOnly:  true,
		}

		container.VolumeMounts = append(container.VolumeMounts, volumeMount)
	}
	return container, podSpec
}

func (c *CmClient) GetDeploymentLabels(
	ctx context.Context,
	namespace string,
	deploymentName string,
) (*map[string]string, error) {

	client := c.KubeClient
	deploy, err := client.AppsV1().
		Deployments(namespace).
		Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	return &deploy.Labels, nil
}

func httpProbe(p *dto.HTTPProbe) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path: p.Path,
				Port: intstr.IntOrString{
					Type:   intstr.Int,
					IntVal: p.Port,
				},
			},
		},
	}
}
