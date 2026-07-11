package kube

import (
	"cm-api/dto"
	"cm-api/models"
	"cm-api/utils"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

const (
	JobLabelKey   = BuildJobIdentifierLabel
	JobLabelValue = BuildJobIdentifierValue
)

func (c *CmClient) StartJobController() {

	var logger = utils.GetLogger(nil, utils.GetLogOptions())

	labelSelector := labels.Set{
		JobLabelKey: JobLabelValue,
	}.AsSelector().String()

	factory := informers.NewSharedInformerFactoryWithOptions(
		c.KubeClient,
		30*time.Second,
		informers.WithNamespace(CmNamespace),
		informers.WithTweakListOptions(func(opts *metav1.ListOptions) {
			opts.LabelSelector = labelSelector
		}),
	)

	jobInformer := factory.Batch().V1().Jobs().Informer()

	jobInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		UpdateFunc: c.onJobUpdate,
	})

	stopCh := make(chan struct{})
	defer close(stopCh)

	// Handle SIGTERM / SIGINT
	sigCh := make(chan os.Signal, 1)
	defer close(sigCh)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Starting Job controller...")
	factory.Start(stopCh)

	if !cache.WaitForCacheSync(stopCh, jobInformer.HasSynced) {
		logger.Error("timed out waiting for job caches to sync")
		panic("timed out waiting for job caches to sync")
	}

	logger.Info("Job controller synced and running")

	select {
	case <-stopCh:
		logger.Info("Stopping job controller (stopCh closed)")
		panic("timed out waiting for caches to sync")
	case sig := <-sigCh:
		logger.Info("Stopping job controller", "signal", sig)
		return
	}

}

func (c *CmClient) onJobUpdate(oldObj, newObj any) {

	logger = utils.GetLogger(nil, utils.GetLogOptions())

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	oldJob := oldObj.(*batchv1.Job)
	newJob := newObj.(*batchv1.Job)

	if oldJob.ResourceVersion == newJob.ResourceVersion {
		return
	}

	serviceIdStr, ok := newJob.Labels[BuildJobServiceIdLabel]

	if !ok {
		return
	}

	serviceId, err := strconv.Atoi(serviceIdStr)

	if err != nil {
		return
	}

	logger.Info("job update event", "resourceversion", newJob.ResourceVersion)

	inserted, err := c.KubeEventRepo.InsertIfNotExists(ctx, &models.KubernetesEvent{
		ServiceID:       uint(serviceId),
		Name:            newJob.Name,
		Kind:            newJob.Kind,
		ResourceVersion: newJob.ResourceVersion,
	})

	if err != nil {
		return
	}

	if !inserted {
		logger.Info("job update", "inserted", inserted, "serviceid", serviceId)
		return
	}

	logger.Info("job update", "inserted", inserted, "serviceid", serviceId)

	triggeredBy, ok := newJob.Labels[TriggeredByLabel]

	if !ok {
		logger.Error("triggered by not found")
		return
	}

	buildversionTag, ok := newJob.Labels[BuildVersionTag]

	if !ok {
		logger.Error("build version tag by not found")
		return
	}

	deploymentName, ok := newJob.Labels[DeploymentNameLabel]

	if !ok {
		logger.Error("deployment name not found")
		return
	}

	buildversionInt, err := strconv.Atoi(buildversionTag)
	if err != nil {
		logger.Error("Build version not found")
		return
	}

	logger.Info("got job with", "versiontag", buildversionInt, "deploymentname", deploymentName, "triggeredby", triggeredBy)

	oldJobStatus := GetJobPhase(oldJob)
	jobStatus := GetJobPhase(newJob)

	if oldJobStatus == jobStatus {
		logger.Info("Got same job status returning", "oldjob", oldJobStatus, "newjob", jobStatus)
		return
	}

	logger.Info("Got different job status returning", "oldjob", oldJobStatus, "newjob", jobStatus)

	jobMetaData := BuildJobObservedSummaryMap(newJob)

	if jobStatus == JobCompleted {

		serviceStatusEvent := models.ServiceStatusEvent{
			ServiceID:    uint(serviceId),
			Category:     models.CategoryDeploy,
			Type:         models.BuildSucceeded,
			Message:      "Build succeeded",
			Metadata:     jobMetaData,
			TriggeredBy:  triggeredBy,
			DeploymentID: deploymentName,
			WorkflowID:   newJob.Name,
			OccurredAt:   time.Now(),
			ImageTag:     buildversionInt,
		}
		logger.Info("job completed pushing event to queue", "type", models.BuildSucceeded)
		c.PushServiceEvent(serviceStatusEvent)
		c.DeleteBuildJob(ctx, CmNamespace, newJob.Name)
	}

	if jobStatus == JobFailed {
		// handle failure
		serviceId, _ := strconv.Atoi(serviceIdStr)
		info, err := ResolveJobFailure(ctx, c.KubeClient, newJob, newJob.Namespace)
		if err != nil {
			logger.Error("Error updating the failure for ", "service", serviceId, "error", err.Error())
			return
		}

		meta := models.JSONMap{
			"jobName": newJob.Name,
			"source":  info.Source,
		}

		if info.PodName != "" {
			meta["pod"] = info.PodName
		}
		if info.Container != "" {
			meta["container"] = info.Container
		}
		if info.ExitCode != nil {
			meta["exitCode"] = *info.ExitCode
		}

		serviceStatusEvent := models.ServiceStatusEvent{
			ServiceID:    uint(serviceId),
			Category:     models.CategoryDeploy,
			Type:         models.BuildFailed,
			Message:      info.Reason,
			Metadata:     meta,
			TriggeredBy:  triggeredBy,
			DeploymentID: deploymentName,
			WorkflowID:   newJob.Name,
			OccurredAt:   time.Now(),
			ImageTag:     buildversionInt,
		}

		logger.Info("job failed pushing event to queue", "type", models.BuildFailed)

		c.PushServiceEvent(serviceStatusEvent)

		c.DeleteBuildJob(ctx, CmNamespace, newJob.Name)
	}

	fmt.Printf(
		"[UPDATE] Job %s/%s status %s | Active=%d Succeeded=%d Failed=%d\n",
		newJob.Namespace,
		newJob.Name,
		jobStatus,
		newJob.Status.Active,
		newJob.Status.Succeeded,
		newJob.Status.Failed,
	)
}

func ResolveJobFailure(
	ctx context.Context,
	kube kubernetes.Interface,
	job *batchv1.Job,
	namespace string,
) (*dto.JobFailureInfo, error) {

	// 1️⃣ Job-level failure (official reason)
	for _, c := range job.Status.Conditions {
		if c.Type == batchv1.JobFailed && c.Status == corev1.ConditionTrue {
			return &dto.JobFailureInfo{
				Reason:  c.Reason,
				Message: c.Message,
				Source:  "Job",
			}, nil
		}
	}

	// 2️⃣ Get Pods for Job
	pods, err := kube.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: "job-name=" + job.Name,
	})
	if err != nil {
		return nil, err
	}

	// 3️⃣ Inspect Pod + Container failures
	for _, pod := range pods.Items {

		// Pod-level failure
		if pod.Status.Phase == corev1.PodFailed {
			for _, cs := range pod.Status.ContainerStatuses {
				if cs.State.Terminated != nil {
					t := cs.State.Terminated
					return &dto.JobFailureInfo{
						Reason:    t.Reason,
						Message:   t.Message,
						ExitCode:  &t.ExitCode,
						Container: cs.Name,
						PodName:   pod.Name,
						Source:    "Container",
					}, nil
				}
			}
		}

		// Waiting states (ImagePull, CrashLoop, etc.)
		for _, cs := range pod.Status.ContainerStatuses {
			if cs.State.Waiting != nil {
				w := cs.State.Waiting
				return &dto.JobFailureInfo{
					Reason:    w.Reason,
					Message:   w.Message,
					Container: cs.Name,
					PodName:   pod.Name,
					Source:    "Container",
				}, nil
			}
		}
	}

	// 4️⃣ Events fallback (infra failures)
	for _, pod := range pods.Items {
		events, err := kube.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
			FieldSelector: "involvedObject.name=" + pod.Name,
		})
		if err != nil {
			continue
		}

		for _, e := range events.Items {
			if e.Type == corev1.EventTypeWarning {
				return &dto.JobFailureInfo{
					Reason:  e.Reason,
					Message: e.Message,
					PodName: pod.Name,
					Source:  "Event",
				}, nil
			}
		}
	}

	return nil, nil
}

type JobPhase string

const (
	JobCompleted   JobPhase = "completed"
	JobFailed      JobPhase = "failed"
	JobProgressing JobPhase = "progressing"
)

func GetJobPhase(job *batchv1.Job) JobPhase {
	if job == nil {
		return JobProgressing
	}

	for _, c := range job.Status.Conditions {
		if c.Status != "True" {
			continue
		}

		switch c.Type {
		case batchv1.JobComplete:
			return JobCompleted
		case batchv1.JobFailed:
			return JobFailed
		}
	}

	return JobProgressing
}
