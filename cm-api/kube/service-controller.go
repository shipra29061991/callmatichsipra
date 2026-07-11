package kube

import (
	"cm-api/utils"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/tools/cache"
)

const (
	ServiceLabelKey   = "app.kubernetes.io/managed-by"
	ServiceLabelValue = "cm-builder"
)

func (c *CmClient) StartServiceController() {

	var logger = utils.GetLogger(nil, utils.GetLogOptions())

	labelSelector := labels.Set{
		ServiceLabelKey: ServiceLabelValue,
	}.AsSelector().String()

	factory := informers.NewSharedInformerFactoryWithOptions(
		c.KubeClient,
		30*time.Second,
		informers.WithTweakListOptions(func(opts *metav1.ListOptions) {
			opts.LabelSelector = labelSelector
		}),
	)

	serviceInformer := factory.Core().V1().Services().Informer()

	serviceInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		UpdateFunc: c.onServiceChange,
	})

	stopCh := make(chan struct{})
	defer close(stopCh)

	// Handle SIGTERM / SIGINT
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Starting Service controller...")
	factory.Start(stopCh)

	if !cache.WaitForCacheSync(stopCh, serviceInformer.HasSynced) {
		logger.Error("timed out waiting for service caches to sync")
		panic("timed out waiting for service caches to sync")
	}

	logger.Info("Service controller synced and running")

	select {
	case <-stopCh:
		logger.Info("Stopping service controller (stopCh closed)")
		panic("timed out waiting for caches to sync")
	case sig := <-sigCh:
		logger.Info("Stopping service controller", "signal", sig)
		return
	}

}

func (c *CmClient) onServiceChange(oldObj any, newObj any) {
	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	svc, ok := newObj.(*corev1.Service)
	if !ok {
		logger.Error("Not able to cast object to service")
		return
	}

	// Only LoadBalancer services
	if svc.Spec.Type != corev1.ServiceTypeLoadBalancer {
		return
	}

	// Must be AWS NLB
	if svc.Spec.LoadBalancerClass == nil && *svc.Spec.LoadBalancerClass != "service.k8s.aws/nlb" {
		// handle NLB service
		return
	}

	ingress := svc.Status.LoadBalancer.Ingress
	if len(ingress) == 0 {
		return
	}

	hostname := ingress[0].Hostname
	if hostname == "" {
		return
	}

	c.CheckNLB(svc, ctx, hostname)

}

func (c *CmClient) CheckSVC(svc *corev1.Service, ctx context.Context) {

	if svc.Annotations["cm.io/svc-ready"] == "true" {
		return
	}

	hostname := ServiceClusterHost(svc)

	if err := c.OnSVCReady(svc, hostname); err != nil {
		logger.Error("Error while updating service url", "err", err.Error())
		return
	}

	c.markSVCReady(svc, ctx)

}

func (c *CmClient) CheckNLB(svc *corev1.Service, ctx context.Context, hostname string) {
	// Optional: ensure this runs once
	if svc.Annotations["cm.io/nlb-ready"] == "true" {
		return
	}

	if err := c.OnNLBReady(svc, hostname); err != nil {
		// log error, retry will happen on next update
		logger.Error("Error while updating service url", "err", err.Error())
		return
	}

	// Mark processed
	c.markNLBReady(svc, ctx)

}

func (cm *CmClient) OnNLBReady(svc *corev1.Service, hostname string) error {

	serviceIDStr, ok := svc.Labels[ServiceIdLabel]
	if !ok {
		return errors.New("Service if not found in labels")
	}

	serviceId, err := strconv.Atoi(serviceIDStr)

	if err != nil {
		return err
	}

	err = cm.ServiceRepo.UpdatePublicUrl(uint(serviceId), hostname)
	if err != nil {
		return err
	}
	return nil
}

func (c *CmClient) markNLBReady(svc *corev1.Service, ctx context.Context) {
	patch := []byte(`{
        "metadata": {
            "annotations": {
                "cm.io/nlb-ready": "true"
            }
        }
    }`)

	_, _ = c.KubeClient.CoreV1().
		Services(svc.Namespace).
		Patch(
			ctx,
			svc.Name,
			types.MergePatchType,
			patch,
			metav1.PatchOptions{},
		)
}

func (c *CmClient) markSVCReady(svc *corev1.Service, ctx context.Context) {
	patch := []byte(`{
        "metadata": {
            "annotations": {
                "cm.io/svc-ready": "true"
            }
        }
    }`)

	_, _ = c.KubeClient.CoreV1().
		Services(svc.Namespace).
		Patch(
			ctx,
			svc.Name,
			types.MergePatchType,
			patch,
			metav1.PatchOptions{},
		)
}

func (cm *CmClient) OnSVCReady(svc *corev1.Service, hostname string) error {

	serviceIDStr, ok := svc.Labels[ServiceIdLabel]
	if !ok {
		return errors.New("Service if not found in labels")
	}

	serviceId, err := strconv.Atoi(serviceIDStr)

	if err != nil {
		return err
	}

	err = cm.ServiceRepo.UpdatePrivateUrl(uint(serviceId), hostname)
	if err != nil {
		return err
	}
	return nil
}

func ServiceClusterHost(svc *corev1.Service) string {
	if svc == nil {
		return ""
	}

	name := svc.Name
	namespace := svc.Namespace

	// Default namespace fallback (just in case)
	if namespace == "" {
		namespace = "default"
	}

	return fmt.Sprintf("%s.%s.svc", name, namespace)
}
