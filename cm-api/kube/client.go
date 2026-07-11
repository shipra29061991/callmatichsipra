package kube

import (
	"cm-api/aws"
	"cm-api/models"
	"cm-api/repository"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type CmClient struct {
	KubeClient            kubernetes.Interface
	DB                    *gorm.DB
	EnvRepo               *repository.EnvironmentRepository
	EnvVarRepo            *repository.EnvironmentVariableRepository
	EnvVarMappingRepo     *repository.EnvironmentMappingRepository
	KubeEventRepo         *repository.KubernetesEventRepository
	ServiceRepo           repository.ServiceRepository
	ServiceEventRepo      repository.ServiceStatusEventRepository
	InstanceTypeRepo      repository.InstanceTypeRepository
	SourceRangeRepo       repository.SourceRangeRepository
	ProjectRepo           *repository.ProjectRepository
	ECRClient             *aws.ECRClient
	ServiceEventChan      chan models.ServiceStatusEvent
	NotificationEventChan chan models.ServiceStatusEvent
	EventsLock            *LockManager[string]
	ReplicaSetRepo        *repository.ReplicaSetRepository
}

func NewClient(db *gorm.DB, ecrclient *aws.ECRClient) (*CmClient, *rest.Config, error) {
	// Try in-cluster config first
	config, err := rest.InClusterConfig()

	if err == nil {

		logger.Info("starting kube client in cluster", "config", fmt.Sprintf("%T", config))

		client, err := kubernetes.NewForConfig(config)

		logger.Debug("started kube client in cluster", "client", client)

		if err == nil {

			return &CmClient{
				KubeClient:        client,
				DB:                db,
				EnvRepo:           repository.NewEnvironmentRepository(db),
				EnvVarRepo:        repository.NewEnvironmentVariableRepository(db),
				EnvVarMappingRepo: repository.NewEnvironmentMappingRepository(db),
				ServiceRepo:       repository.NewServiceRepository(db),
				ServiceEventRepo:  repository.NewServiceStatusEventRepository(db),
				InstanceTypeRepo:  repository.NewInstanceTypeRepository(db),
				SourceRangeRepo:   repository.NewSourceRangeRepository(db),
				ECRClient:         ecrclient,
				KubeEventRepo:     repository.NewKubernetesEventRepository(db),
				ReplicaSetRepo:    repository.NewReplicaSetRepository(db),
				ServiceEventChan:  make(chan models.ServiceStatusEvent),
				EventsLock:        NewLockManager[string](),
				ProjectRepo:       repository.NewProjectRepository(db),
			}, config, nil
		}

		return nil, nil, err

	}

	// Fallback to kubeconfig
	kubeconfig := os.Getenv("KUBECONFIG")

	if kubeconfig == "" {
		home, _ := os.UserHomeDir()
		kubeconfig = filepath.Join(home, ".kube", "config")
	}

	config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)

	logger.Info("starting kube client out of cluster", "config", fmt.Sprintf("%T", config))

	if err != nil {
		return nil, nil, err
	}

	client, err := kubernetes.NewForConfig(config)

	logger.Debug("started kube client out of cluster", "client", fmt.Sprintf("%T", client))

	if err == nil {

		return &CmClient{
			KubeClient:        client,
			DB:                db,
			EnvRepo:           repository.NewEnvironmentRepository(db),
			EnvVarRepo:        repository.NewEnvironmentVariableRepository(db),
			EnvVarMappingRepo: repository.NewEnvironmentMappingRepository(db),
			ServiceRepo:       repository.NewServiceRepository(db),
			ServiceEventRepo:  repository.NewServiceStatusEventRepository(db),
			InstanceTypeRepo:  repository.NewInstanceTypeRepository(db),
			SourceRangeRepo:   repository.NewSourceRangeRepository(db),
			ECRClient:         ecrclient,
			KubeEventRepo:     repository.NewKubernetesEventRepository(db),
			ServiceEventChan:  make(chan models.ServiceStatusEvent),
			ReplicaSetRepo:    repository.NewReplicaSetRepository(db),
			EventsLock:        NewLockManager[string](),
			ProjectRepo:       repository.NewProjectRepository(db),
		}, config, nil

	}

	return nil, nil, err
}

func (cm *CmClient) PushServiceEvent(serviceEvent models.ServiceStatusEvent) {
	cm.ServiceEventChan <- serviceEvent
}

func (cm *CmClient) ListenServiceEvents(ctx context.Context) {

	for {
		select {
		case <-ctx.Done():
			logger.Info("service listner closed")
			return
		case item := <-cm.ServiceEventChan:
			logger.Info("got event for service", "serviceid", item.ServiceID)
			cm.HandleStatusEvents(ctx, item)
		}
	}
}
