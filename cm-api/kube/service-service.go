package kube

import (
	"cm-api/dto"
	"context"
	"reflect"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func (c *CmClient) CreateOrUpdateService(
	ctx context.Context,
	p dto.ServiceParams,
) (*corev1.Service, bool, error) {

	desired := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      p.Name,
			Namespace: p.Namespace,
			Labels:    p.Labels,
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceType(p.Type),
			Selector: p.Selector,
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Protocol:   corev1.ProtocolTCP,
					Port:       p.Port,
					TargetPort: intstr.FromInt(int(p.TargetPort)),
				},
			},
		},
	}

	// LoadBalancer specific config
	if p.Type == string(corev1.ServiceTypeLoadBalancer) {
		if desired.Annotations == nil {
			desired.Annotations = map[string]string{}
		}

		desired.Annotations["service.beta.kubernetes.io/aws-load-balancer-scheme"] = "internet-facing"
		desired.Annotations["service.beta.kubernetes.io/aws-load-balancer-nlb-target-type"] = "ip"
		desired.Annotations["service.beta.kubernetes.io/aws-load-balancer-healthcheck-protocol"] = "http"
		if p.Subnets != nil {
			desired.Annotations["service.beta.kubernetes.io/aws-load-balancer-subnets"] = *p.Subnets
		}

		if len(p.SourceRanges) > 0 {
			desired.Annotations["service.beta.kubernetes.io/load-balancer-source-ranges"] =
				strings.Join(p.SourceRanges, ",")
		}

		desired.Spec.LoadBalancerClass = Ptr("service.k8s.aws/nlb")
	}

	existing, err := c.KubeClient.CoreV1().
		Services(p.Namespace).
		Get(ctx, p.Name, metav1.GetOptions{})

	if apierrors.IsNotFound(err) {
		svc, err := c.KubeClient.CoreV1().
			Services(p.Namespace).
			Create(ctx, desired, metav1.CreateOptions{})
		return svc, true, err
	}

	if err != nil {
		return nil, false, err
	}

	changed := false

	// Compare and update mutable fields
	if !reflect.DeepEqual(existing.Labels, desired.Labels) {
		existing.Labels = desired.Labels
		changed = true
	}

	if !reflect.DeepEqual(existing.Annotations, desired.Annotations) {
		existing.Annotations = desired.Annotations
		changed = true
	}

	if !reflect.DeepEqual(existing.Spec.Ports, desired.Spec.Ports) {
		existing.Spec.Ports = desired.Spec.Ports
		changed = true
	}

	if !reflect.DeepEqual(existing.Spec.Selector, desired.Spec.Selector) {
		existing.Spec.Selector = desired.Spec.Selector
		changed = true
	}

	if existing.Spec.Type != desired.Spec.Type {
		existing.Spec.Type = desired.Spec.Type
		changed = true
	}

	if !reflect.DeepEqual(existing.Spec.LoadBalancerClass, desired.Spec.LoadBalancerClass) {
		existing.Spec.LoadBalancerClass = desired.Spec.LoadBalancerClass
		changed = true
	}

	if !changed {
		return existing, false, nil
	}

	updated, err := c.KubeClient.CoreV1().
		Services(p.Namespace).
		Update(ctx, existing, metav1.UpdateOptions{})

	return updated, true, err
}
