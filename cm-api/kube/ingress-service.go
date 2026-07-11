package kube

import (
	"context"
	"fmt"
	"strings"

	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *CmClient) CreateHAProxyIngress(
	namespace, ingressName, serviceName, host string,
	servicePort int32,
	enableCORS bool,
	allowedOrigins string,
	ipAllowlist []string,
) error {

	pathType := networkingv1.PathTypePrefix

	annotations := map[string]string{
		"kubernetes.io/ingress.class": "haproxy",

		// ✅ Force HTTP → HTTPS redirect
		"haproxy.org/ssl-redirect": "true",
		// "haproxy.org/path-rewrite": "/",

		// WebSocket support
		"haproxy.org/timeout-client":  "1h",
		"haproxy.org/timeout-server":  "1h",
		"haproxy.org/timeout-connect": "5s",
	}

	// CORS
	if enableCORS {
		annotations["haproxy.org/cors-enable"] = "true"

		if allowedOrigins != "" {
			annotations["haproxy.org/cors-allow-origin"] = allowedOrigins
		} else {
			annotations["haproxy.org/cors-allow-origin"] = "*"
		}

		annotations["haproxy.org/cors-allow-methods"] = "GET, POST, PUT, DELETE, OPTIONS"
		annotations["haproxy.org/cors-allow-headers"] = "*"
	}

	// IP Allowlist
	if len(ipAllowlist) > 0 {
		annotations["haproxy.org/whitelist"] = strings.Join(ipAllowlist, ",")
	}

	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        ingressName,
			Namespace:   namespace,
			Annotations: annotations,
		},
		Spec: networkingv1.IngressSpec{
			// ✅ TLS is REQUIRED for redirect to work
			// TLS: []networkingv1.IngressTLS{
			// 	{
			// 		Hosts:      []string{host},
			// 		SecretName: "haproxy-kubernetes-ingress-default-cert", // or your custom secret
			// 	},
			// },
			Rules: []networkingv1.IngressRule{
				{
					Host: host,
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/",
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: serviceName,
											Port: networkingv1.ServiceBackendPort{
												Number: servicePort,
											},
										},
									},
								},
							},
						},
					},
				},
			},
			IngressClassName: Ptr("haproxy"),
		},
	}

	existing, err := c.KubeClient.NetworkingV1().
		Ingresses(namespace).
		Get(context.TODO(), ingressName, metav1.GetOptions{})

	if apierrors.IsNotFound(err) {
		_, err = c.KubeClient.NetworkingV1().
			Ingresses(namespace).
			Create(context.TODO(), ingress, metav1.CreateOptions{})
		if err != nil {
			return fmt.Errorf("failed to create ingress: %w", err)
		}
		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get ingress: %w", err)
	}

	existing.Annotations = ingress.Annotations
	existing.Labels = ingress.Labels
	existing.Spec = ingress.Spec

	_, err = c.KubeClient.NetworkingV1().
		Ingresses(namespace).
		Update(context.TODO(), existing, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update ingress: %w", err)
	}

	return nil
}
