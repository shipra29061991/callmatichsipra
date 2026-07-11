package kube

import (
	"cm-api/dto"
	"context"
	"fmt"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (j *CmClient) CreateOrReplaceJob(
	ctx context.Context,
	req dto.BuildJobRequest,
) error {

	jobsClient := j.KubeClient.BatchV1().Jobs(req.Namespace)

	// default backoff = 0
	backoff := int32(0)

	// 1. Delete job if it exists
	_, err := jobsClient.Get(ctx, req.JobName, metav1.GetOptions{})
	if err == nil {
		propagation := metav1.DeletePropagationForeground
		if err := jobsClient.Delete(ctx, req.JobName, metav1.DeleteOptions{
			PropagationPolicy: &propagation,
		}); err != nil {
			return fmt.Errorf("delete job failed: %w", err)
		}

		// wait until deleted
		for {
			_, err := jobsClient.Get(ctx, req.JobName, metav1.GetOptions{})
			if apierrors.IsNotFound(err) {
				break
			}
			time.Sleep(30 * time.Millisecond)
		}
	} else if !apierrors.IsNotFound(err) {
		return fmt.Errorf("get job failed: %w", err)
	}

	// 2. Build job spec
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.JobName,
			Namespace: req.Namespace,
			Labels:    req.Labels,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: &backoff,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: req.PodLabels,
				},
				Spec: corev1.PodSpec{
					RestartPolicy:      corev1.RestartPolicyNever,
					ServiceAccountName: BuilderServiceAccount,
					Containers: []corev1.Container{
						{
							Name:            "app",
							Image:           req.BuilderImage,
							ImagePullPolicy: corev1.PullAlways,
							EnvFrom: []corev1.EnvFromSource{
								{
									ConfigMapRef: &corev1.ConfigMapEnvSource{
										LocalObjectReference: corev1.LocalObjectReference{
											Name: req.EnvConfigMapName,
										},
									},
								},
							},
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("500m"),
									corev1.ResourceMemory: resource.MustParse("512Mi"),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("2"),
									corev1.ResourceMemory: resource.MustParse("4Gi"),
								},
							},
							VolumeMounts: func() []corev1.VolumeMount {
								mounts := []corev1.VolumeMount{}
								if req.VolumeConfigMapName != "" {
									mounts = append(mounts, corev1.VolumeMount{
										Name:      "private-key-volume",
										MountPath: KeyMountPath,
										ReadOnly:  true,
									})
								}
								return append(mounts, corev1.VolumeMount{
									Name:      "service-env-volume",
									MountPath: "/root/svcenv",
									ReadOnly:  true,
								})
							}(),
						},
					},
					Volumes: func() []corev1.Volume {
						volumes := []corev1.Volume{}
						if req.VolumeConfigMapName != "" {
							volumes = append(volumes, corev1.Volume{
								Name: "private-key-volume",
								VolumeSource: corev1.VolumeSource{
									Secret: &corev1.SecretVolumeSource{
										SecretName: req.VolumeConfigMapName,
										Items: []corev1.KeyToPath{
											{
												Key:  KeyName,
												Path: KeyName,
											},
										},
									},
								},
							})
						}
						return append(volumes, corev1.Volume{
							Name: "service-env-volume",
							VolumeSource: corev1.VolumeSource{
								ConfigMap: &corev1.ConfigMapVolumeSource{
									LocalObjectReference: corev1.LocalObjectReference{
										Name: req.SvcConfigMapName,
									},
									Items: []corev1.KeyToPath{
										{
											Key:  "env",
											Path: "env",
										},
									},
								},
							},
						})
					}(),
				},
			},
		},
	}

	// 3. Create job
	if _, err := jobsClient.Create(ctx, job, metav1.CreateOptions{}); err != nil {
		return fmt.Errorf("create job failed: %w", err)
	}

	return nil
}
