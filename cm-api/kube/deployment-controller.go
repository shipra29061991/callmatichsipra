package kube

import (
	"cm-api/models"
	"cm-api/utils"
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/tools/cache"
)

func (cm *CmClient) StartDeploymentController() {
	labelSelector := labels.Set{
		CmMangebyLabel: CmManagebyValue,
	}.AsSelector().String()

	logger = utils.GetLogger(nil, utils.GetLogOptions())

	factory := informers.NewSharedInformerFactoryWithOptions(
		cm.KubeClient,
		30*time.Second,
		informers.WithTweakListOptions(func(opts *metav1.ListOptions) {
			opts.LabelSelector = labelSelector
		}),
	)

	deploymentInformer := factory.Apps().V1().Deployments().Informer()

	deploymentInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		UpdateFunc: cm.onDeploymentUpdate,
	})

	stopCh := make(chan struct{})
	defer close(stopCh)

	// Handle SIGTERM / SIGINT
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Starting Deployment controller...")
	factory.Start(stopCh)

	if !cache.WaitForCacheSync(stopCh, deploymentInformer.HasSynced) {

		logger.Error("timed out waiting for deployment caches to sync")
		panic("deployment controller stopped")
	}

	logger.Info("Deployment controller synced and running")

	select {
	case <-stopCh:
		logger.Info("Stopping Deployment controller (stopCh closed)")
		panic("deployment controller stopped")
	case sig := <-sigCh:
		logger.Info("Stopping Deployment controller", "signal", sig)
		return
	}
}

func (cm *CmClient) onDeploymentUpdate(oldObj any, newObj any) {

	logger = utils.GetLogger(nil, utils.GetLogOptions())

	oldDeployment := oldObj.(*appsv1.Deployment)
	newDeployment := newObj.(*appsv1.Deployment)

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	if oldDeployment.ResourceVersion == newDeployment.ResourceVersion {
		return
	}

	serviceIdStr, ok := newDeployment.Labels[BuildJobServiceIdLabel]

	if !ok {
		logger.Error("ServiceId not found on the deployment", "serviceId", serviceIdStr)
		return
	}

	serviceId, _ := strconv.Atoi(serviceIdStr)

	inserted, err := cm.KubeEventRepo.InsertIfNotExists(ctx, &models.KubernetesEvent{
		ServiceID:       uint(serviceId),
		Name:            newDeployment.Name,
		Kind:            newDeployment.Kind,
		ResourceVersion: newDeployment.ResourceVersion,
	})

	if err != nil {
		return
	}

	if !inserted {
		logger.Info("deployment update", "inserted", inserted, "serviceid", serviceId)
		return
	}

	logger.Info("Deployment update", "inserted", inserted, "serviceid", serviceId)
	// logger.Info("Deployment updated for service", "id", serviceId)

	depMetaData := BuildDeploymentObservedSummaryMap(newDeployment)

	buildversionTag, ok := newDeployment.Labels[BuildVersionTag]
	if !ok {
		logger.Error("Build version not found")
		return
	}

	buildversionInt, err := strconv.Atoi(buildversionTag)

	if err != nil {
		logger.Error("Build version not found")
		return
	}

	changed, live := cm.CheckIfServiceOnlineEvent(ctx, serviceId, oldDeployment, newDeployment)

	if changed {
		if live {
			deployevent := models.ServiceStatusEvent{
				ServiceID:    uint(serviceId),
				DeploymentID: newDeployment.Name,
				WorkflowID:   newDeployment.Name,
				Message:      "Deploy Live",
				ImageTag:     buildversionInt,
				TriggeredBy:  "user",
				Type:         models.DeployLive,
				Metadata:     depMetaData,
				OccurredAt:   time.Now(),
			}
			cm.PushServiceEvent(deployevent)

		} else {

			deployevent := models.ServiceStatusEvent{
				ServiceID:    uint(serviceId),
				DeploymentID: newDeployment.Name,
				WorkflowID:   newDeployment.Name,
				Message:      "Deploy Failed",
				ImageTag:     buildversionInt,
				TriggeredBy:  "user",
				Type:         models.DeployFailed,
				Metadata:     depMetaData,
				OccurredAt:   time.Now(),
			}
			cm.PushServiceEvent(deployevent)

		}
	}

	oldDepStatus, err := cm.GetDeploymentCmStatus(ctx, oldDeployment)

	newDepStatus, err := cm.GetDeploymentCmStatus(ctx, newDeployment)

	if newDepStatus == nil {
		logger.Info("Replicaset in nil status")
		return
	}

	if oldDepStatus != nil {
		if *oldDepStatus == *newDepStatus {
			logger.Info("Replicaset in same status", "old status", oldDepStatus, "new status", newDepStatus)
			return
		}
	}

	if *newDepStatus == models.ReplicaSetCreated {

		deployevent := models.ServiceStatusEvent{
			ServiceID:    uint(serviceId),
			DeploymentID: newDeployment.Name,
			WorkflowID:   newDeployment.Name,
			Message:      "New replica created",
			ImageTag:     buildversionInt,
			TriggeredBy:  "user",
			Type:         models.ReplicaSetCreated,
			Metadata:     depMetaData,
			OccurredAt:   time.Now(),
		}

		logger.Info("Pushing event", "event", models.ReplicaSetCreated, "serviceid", serviceId)
		cm.PushServiceEvent(deployevent)
	}

	if *newDepStatus == models.ReplicaSetFailed {
		deployevent := models.ServiceStatusEvent{
			ServiceID:    uint(serviceId),
			DeploymentID: newDeployment.Name,
			WorkflowID:   newDeployment.Name,
			Message:      "New replica failed",
			ImageTag:     buildversionInt,
			TriggeredBy:  "user",
			Type:         models.ReplicaSetFailed,
			Metadata:     depMetaData,
			OccurredAt:   time.Now(),
		}

		logger.Info("Pushing event", "event", models.ReplicaSetFailed, "serviceid", serviceId)
		cm.PushServiceEvent(deployevent)
	}

	if *newDepStatus == models.ReplicaSetAvailable {
		deployevent := models.ServiceStatusEvent{
			ServiceID:    uint(serviceId),
			DeploymentID: newDeployment.Name,
			WorkflowID:   newDeployment.Name,
			Message:      "New replica live",
			ImageTag:     buildversionInt,
			TriggeredBy:  "user",
			Type:         models.ReplicaSetAvailable,
			Metadata:     depMetaData,
			OccurredAt:   time.Now(),
		}
		logger.Info("Pushing event", "event", models.ReplicaSetAvailable, "serviceid", serviceId)
		cm.PushServiceEvent(deployevent)
	}
}

func (cm *CmClient) CheckIfServiceOnlineEvent(
	ctx context.Context,
	serviceId int,
	oldDep *appsv1.Deployment,
	newDep *appsv1.Deployment,
) (bool, bool) {

	logger = utils.GetLogger(nil, utils.GetLogOptions())
	var oldAvlCondStatus bool = false
	var newAvlCondStatus bool = false

	for _, cond := range oldDep.Status.Conditions {
		if cond.Type == appsv1.DeploymentAvailable && cond.Status == "True" {
			oldAvlCondStatus = true
		}
	}

	for _, cond := range newDep.Status.Conditions {
		if cond.Type == appsv1.DeploymentAvailable && cond.Status == "True" {
			newAvlCondStatus = true

		}
	}

	if oldAvlCondStatus != newAvlCondStatus {
		logger.Info("Service availability changed", "from", oldAvlCondStatus, "to", newAvlCondStatus)
		return true, newAvlCondStatus
	}
	logger.Info("Service availability same", "from", oldAvlCondStatus, "to", newAvlCondStatus)
	return false, oldAvlCondStatus

}

// IsBeforeInitialReplicaSetActivation returns true if the deployment
// has not yet produced an active ReplicaSet (ready or available).
// This represents a normal startup phase and should not be treated as failure.
func (cm *CmClient) IsBeforeInitialReplicaSetActivation(
	ctx context.Context,
	namespace string,
	deploymentName string,
) (bool, error) {

	client := cm.KubeClient
	// 1. Get Deployment
	deploy, err := client.AppsV1().
		Deployments(namespace).
		Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		return false, err
	}

	// 2. Build selector from Deployment
	selector, err := metav1.LabelSelectorAsSelector(deploy.Spec.Selector)
	if err != nil {
		return false, err
	}

	// 3. List ReplicaSets owned by Deployment
	rsList, err := client.AppsV1().
		ReplicaSets(namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: selector.String(),
		})
	if err != nil {
		return false, err
	}

	// Case 1: No ReplicaSet created yet
	if len(rsList.Items) == 0 {
		return true, nil
	}

	// Case 2: More than one ReplicaSet exists → rollout has started
	// Initial activation must have happened at least once
	if len(rsList.Items) > 1 {
		return false, nil
	}

	// Case 3: Exactly one ReplicaSet → check activation
	rs := rsList.Items[0]

	// Not activated yet
	if rs.Status.ReadyReplicas == 0 &&
		rs.Status.AvailableReplicas == 0 {
		return true, nil
	}

	return false, nil
}

func (cm *CmClient) GetDeploymentCmStatus(ctx context.Context, dep *appsv1.Deployment) (*models.ServiceEventType, error) {

	var logger = utils.GetLogger(nil, utils.GetLogOptions())

	if dep == nil {
		return nil, nil
	}

	var progressingStatus bool = false
	var progressingReason string = ""

	logger.Debug("start printing conditions")

	for _, cond := range dep.Status.Conditions {

		logger.Debug("Deployment conditions", "cond", appsv1.DeploymentProgressing, "status", cond.Status, "reason", cond.Reason)
		if cond.Type == appsv1.DeploymentProgressing && cond.Status == "False" {

			progressingStatus = false
			progressingReason = cond.Reason
		}

		if cond.Type == appsv1.DeploymentProgressing && cond.Status == "True" {
			progressingStatus = true
			if cond.Reason == NewRSAvailableReason || cond.Reason == NewReplicaSetReason {
				logger.Debug("Updating progress reason", "oldreason", progressingReason, "newreason", cond.Reason)
				if progressingReason == "" {
					progressingReason = cond.Reason
				}
				if progressingReason != NewRSAvailableReason {
					progressingReason = cond.Reason
				}

			}

		}

	}

	logger.Debug("end printing conditions")

	// if !availableStatus {
	// 	replicaExists, err := cm.IsBeforeInitialReplicaSetActivation(ctx, dep.Namespace, dep.Name)
	// 	if err != nil {
	// 		logger.Error("Error getting replicaset status of the deployment", "name", dep.Name)
	// 		return nil, nil
	// 	}
	// 	if replicaExists {
	// 		return Ptr(models.DeployFailed), nil
	// 	}
	// }

	logger.Debug("Deployment progressing", "status", progressingStatus, "reason", progressingReason)

	if !progressingStatus {
		return Ptr(models.ReplicaSetFailed), nil
	}

	if progressingStatus && progressingReason == NewRSAvailableReason {

		return Ptr(models.ReplicaSetAvailable), nil
	}

	if progressingStatus && progressingReason == NewReplicaSetReason {
		return Ptr(models.ReplicaSetCreated), nil
	}

	return nil, nil
}

func IsDeploymentFailed(dep *appsv1.Deployment) bool {

	if dep == nil {
		return false
	}

	for _, cond := range dep.Status.Conditions {

		if cond.Type == appsv1.DeploymentProgressing &&
			cond.Status == "False" {
			return true
		}

		if cond.Type == appsv1.DeploymentReplicaFailure && cond.Status == "True" {
			return true
		}
	}

	return false

}

func DeploymentHasLabel(
	deploy *appsv1.Deployment,
	labelKey string,
	expectedValue string, // empty = only check existence
) bool {

	if deploy == nil || deploy.Labels == nil {
		return false
	}

	val, exists := deploy.Labels[labelKey]
	if !exists {
		return false
	}

	if expectedValue == "" {
		return true
	}

	return val == expectedValue
}
