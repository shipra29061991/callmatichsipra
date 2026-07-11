package kube

import (
	"cm-api/aws"
	"cm-api/bitbucket"
	"cm-api/dto"
	"cm-api/github"
	"cm-api/gitlab"
	"cm-api/models"
	"cm-api/notification"
	"cm-api/repository"
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func (cm *CmClient) BuildServiceBuildJob(
	ctx context.Context,
	service *models.Service,
	source *ResolvedGitSource,
	commit string,
	triggeredBy string,
) error {

	buildjobname := service.CmId

	gitconfigmapname := fmt.Sprintf("%s-gitconfig", buildjobname)

	logger.Info("Preparing git credentials", "name", gitconfigmapname)
	logger.Info("Ensuring the repo for container image", "name", buildjobname)
	repo, err := cm.ECRClient.EnsureRepository(ctx, buildjobname)
	ecrregistry := aws.ExtractECRRegistry(repo)

	logger.Info("Repo of the image", "repo", repo)
	logger.Info("ECR with registry", "registry", ecrregistry)

	buildConfigmapName := fmt.Sprintf("%s-buildconfig", buildjobname)

	logger.Info("Creating build config map", "name", buildConfigmapName)

	downloadURL, commitSHA, err := cm.resolveBuilderDownloadURL(ctx, service, source, commit)
	if err != nil {
		return err
	}

	buildjobConfig := dto.BuilderConfigMap{
		Name:          service.Name,
		Namespace:     service.Namespace,
		BuildCmd:      service.BuildCmd,
		RunCmd:        service.RunCmd,
		GitKeyName:    KeyName,
		ECRRepo:       repo,
		ECRRegistry:   ecrregistry,
		RepoURL:       downloadURL,
		GitToken:      source.AccessToken,
		RepoRef:       buildRepoRefIdentifier(service.GitHubRepository, commitSHA),
		ContainerType: string(service.ContainerType),
		ImageTag:      fmt.Sprintf("%s-%d", buildjobname, service.ImageTag),
		Commit:        commitSHA,
		Branch:        service.Branch,
		DockerFile:    service.DockerFilePath,
	}

	if source.ProviderKind == "ssh" {
		logger.Info("Creating git secret", "name", gitconfigmapname)
		if err := cm.CreateOrUpdatePrivateKeyConfigMap(ctx, source.PrivateKey, gitconfigmapname, CmNamespace); err != nil {
			return err
		}
		logger.Info("Created git secret", "name", gitconfigmapname)
	}

	err = cm.CreateOrUpdateBuildConfigMap(ctx, buildjobConfig, buildConfigmapName, CmNamespace)

	if err != nil {
		return err
	}

	joblabels := map[string]string{
		BuildJobIdentifierLabel: BuildJobIdentifierValue,
		BuildJobServiceIdLabel:  fmt.Sprintf("%d", service.ID),
		TriggeredByLabel:        triggeredBy,
		BuildVersionTag:         fmt.Sprintf("%d", service.ImageTag),
		DeploymentNameLabel:     fmt.Sprintf("deployment-%s", service.CmId),
	}

	podLabels := map[string]string{
		CmAppNameLabel:      fmt.Sprintf("buildjob-%s-%d", buildjobname, service.ImageTag),
		CmAppInstanceLabel:  fmt.Sprintf("buildjob-%s-%d", buildjobname, service.ImageTag),
		CmPodLogLabel:       fmt.Sprintf("%s-%d", service.CmId, service.ImageTag),
		DeploymentNameLabel: fmt.Sprintf("deployment-%s", service.CmId),
	}

	buildJobRequest := dto.BuildJobRequest{
		JobName:             fmt.Sprintf("%s", buildjobname),
		EnvConfigMapName:    buildConfigmapName,
		VolumeConfigMapName: gitconfigmapname,
		Labels:              joblabels,
		PodLabels:           podLabels,
		Namespace:           CmNamespace,
		SvcConfigMapName:    service.CmId,
		BuilderImage:        BuilderImage,
	}

	if source.ProviderKind != "ssh" {
		buildJobRequest.VolumeConfigMapName = ""
		buildJobRequest.BuilderImage = GitBuilderImage
	}

	// ensure namespace exist
	// err = cm.EnsureNamespaceExists(ctx, service.Namespace)

	// if err != nil {
	// 	return err
	// }

	// create the svc envs

	err = cm.DeploySvcEnvMap(ctx, service, CmNamespace)

	if err != nil {
		return err
	}

	logger.Info("Creating build job for service", "name", fmt.Sprintf("%s-buildjob", buildjobname))

	err = cm.CreateOrReplaceJob(ctx, buildJobRequest)

	if err != nil {
		return err
	}
	return nil
}

func buildRepoRefIdentifier(repoPath string, ref string) string {
	repoPath = normalizeRepoPath(repoPath)
	repoPath = strings.ReplaceAll(repoPath, "/", "-")
	return fmt.Sprintf("%s-%s", repoPath, ref)
}

func (cm *CmClient) resolveBuilderDownloadURL(
	ctx context.Context,
	service *models.Service,
	source *ResolvedGitSource,
	commit string,
) (string, string, error) {
	if source.ProviderKind == "ssh" {
		return source.RepoURL, commit, nil
	}

	resolvedCommit := strings.TrimSpace(commit)
	if resolvedCommit == "" || strings.EqualFold(resolvedCommit, "latest") {
		var err error
		resolvedCommit, err = cm.resolveLatestCommit(ctx, service, source)
		if err != nil {
			return "", "", err
		}
	}

	switch source.ProviderKind {
	case "github":
		owner, repoName, err := splitGitHubRepoPath(service.GitHubRepository)
		if err != nil {
			return "", "", err
		}
		return buildGitHubArchiveURL(owner, repoName, resolvedCommit), resolvedCommit, nil
	case "gitlab":
		projectPath := normalizeRepoPath(service.GitHubRepository)
		repoName := pathBase(projectPath)
		if repoName == "" {
			return "", "", fmt.Errorf("invalid gitlab repo path: %s", service.GitHubRepository)
		}
		return buildGitLabArchiveURL(projectPath, repoName, resolvedCommit), resolvedCommit, nil
	case "bitbucket":
		return source.RepoURL, resolvedCommit, nil
	default:
		return source.RepoURL, resolvedCommit, nil
	}
}

func (cm *CmClient) resolveLatestCommit(
	ctx context.Context,
	service *models.Service,
	source *ResolvedGitSource,
) (string, error) {
	switch source.ProviderKind {
	case "github":
		owner, repoName, err := splitGitHubRepoPath(service.GitHubRepository)
		if err != nil {
			return "", err
		}
		latest, err := github.GetLatestCommit(ctx, source.AccessToken, owner, repoName, service.Branch)
		if err != nil {
			return "", err
		}
		return latest.SHA, nil
	case "gitlab":
		latest, err := gitlab.GetLatestCommit(ctx, cm.DB, service.UserID, normalizeRepoPath(service.GitHubRepository), service.Branch)
		if err != nil {
			return "", err
		}
		return latest.ID, nil
	case "bitbucket":
		latest, err := bitbucket.GetLatestCommit(ctx, cm.DB, service.UserID, normalizeRepoPath(service.GitHubRepository), service.Branch)
		if err != nil {
			return "", err
		}
		return latest.ID, nil
	default:
		return "", fmt.Errorf("latest commit resolution is only supported for github, gitlab, and bitbucket providers")
	}
}

func pathBase(repoPath string) string {
	repoPath = strings.Trim(repoPath, "/")
	if repoPath == "" {
		return ""
	}
	parts := strings.Split(repoPath, "/")
	return parts[len(parts)-1]
}

func (cm *CmClient) DeleteServiceBuildJobResources(
	ctx context.Context,
	service *models.Service,
) error {

	buildJobName := fmt.Sprintf("%s", service.CmId)
	namespace := service.Namespace

	gitConfigMapName := fmt.Sprintf("%s-gitconfig", service.CmId)
	buildConfigMapName := fmt.Sprintf("%s-buildconfig", service.CmId)

	logger.Info("Deleting build job resources",
		"job", buildJobName,
		"namespace", namespace,
	)

	// 1. Delete Job
	err := cm.KubeClient.BatchV1().
		Jobs(namespace).
		Delete(ctx, buildJobName, metav1.DeleteOptions{
			PropagationPolicy: ptr.To(metav1.DeletePropagationBackground),
		})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	logger.Info("Deleted build job", "name", buildJobName)

	// 2. Delete Git ConfigMap
	err = cm.KubeClient.CoreV1().
		ConfigMaps(namespace).
		Delete(ctx, gitConfigMapName, metav1.DeleteOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	logger.Info("Deleted git configmap", "name", gitConfigMapName)

	// 3. Delete Build ConfigMap
	err = cm.KubeClient.CoreV1().
		ConfigMaps(namespace).
		Delete(ctx, buildConfigMapName, metav1.DeleteOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	logger.Info("Deleted build configmap", "name", buildConfigMapName)

	return nil
}

func (s *CmClient) DeleteBuildJob(
	ctx context.Context,
	namespace string,
	jobName string,
) error {

	propagationPolicy := metav1.DeletePropagationForeground

	err := s.KubeClient.
		BatchV1().
		Jobs(namespace).
		Delete(ctx, jobName, metav1.DeleteOptions{
			PropagationPolicy: &propagationPolicy,
		})

	if err != nil {
		return fmt.Errorf("failed to delete build job %s: %w", jobName, err)
	}

	return nil
}

func (s *CmClient) DeployCommit(c context.Context, serviceId uint) (int, error) {
	return s.DeployCommitWithTrigger(c, serviceId, "user")
}

func (s *CmClient) DeployCommitWithTrigger(c context.Context, serviceId uint, triggeredBy string) (int, error) {
	service, err := s.ServiceRepo.GetByID(serviceId)
	if err != nil {
		return 0, err
	}

	if service.ServiceType == models.RedisService {
		return s.deployRedisCommit(c, service, triggeredBy)
	}

	err = s.DB.WithContext(c).Transaction(func(tx *gorm.DB) error {

		serviceRepo := repository.NewServiceRepository(tx)

		_, err := serviceRepo.IncrementImageTagAndGet(c, uint(serviceId))

		if err != nil {
			return err
		}

		service, err := serviceRepo.GetByID(uint(serviceId))
		if err != nil {
			return err
		}

		source, err := ResolveGitSource(c, tx, service.UserID, service.SourceProvider, service.GitHubRepository)
		if err != nil {
			return err
		}

		err = s.BuildServiceBuildJob(c, service, source, "latest", triggeredBy)

		if err != nil {
			s.DeleteServiceBuildJobResources(c, service)
			return err
		}

		serviceEventRepo := repository.NewServiceStatusEventRepository(tx)

		err = serviceEventRepo.Create(c, &models.ServiceStatusEvent{
			ServiceID:   service.ID,
			Category:    models.CategoryDeploy,
			Type:        models.BuildStarted,
			OccurredAt:  time.Now(),
			ImageTag:    service.ImageTag,
			TriggeredBy: triggeredBy,
		})

		if err != nil {
			s.DeleteServiceBuildJobResources(c, service)
			return err
		}
		return nil
	})

	var version int

	if err == nil {
		version, err = s.ServiceRepo.GetImageTag(c, serviceId)
		go func() {
			notifyErr := notification.NewService(s.DB).DispatchServiceEvent(context.Background(), models.ServiceStatusEvent{
				ServiceID:   serviceId,
				Category:    models.CategoryDeploy,
				Type:        models.BuildStarted,
				OccurredAt:  time.Now(),
				ImageTag:    version,
				TriggeredBy: triggeredBy,
			})
			if notifyErr != nil {
				logger.Error("failed to dispatch service notification", "serviceId", serviceId, "type", models.BuildStarted, "error", notifyErr.Error())
			}
		}()
		return int(version), err
	}

	return version, err

}

func (s *CmClient) deployRedisCommit(
	ctx context.Context,
	service *models.Service,
	triggeredBy string,
) (int, error) {
	version, err := s.ServiceRepo.IncrementImageTagAndGet(ctx, service.ID)
	if err != nil {
		return 0, err
	}

	service, err = s.ServiceRepo.GetByID(service.ID)
	if err != nil {
		return 0, err
	}

	if err := s.DeployRedisService(ctx, service); err != nil {
		return 0, err
	}

	if err := s.ServiceRepo.UpdateServiceStatus(ctx, service.ID, models.ServiceStatusRunning); err != nil {
		return 0, err
	}

	if err := s.ServiceRepo.UpdateServiceSecondaryStatus(ctx, service.ID, models.ServiceStatusReplicaSetAvl); err != nil {
		return 0, err
	}

	if err := s.ServiceRepo.UpdateActiveTagToImageTag(ctx, service.ID); err != nil {
		return 0, err
	}

	privateURL := fmt.Sprintf("deployment-%s.%s.svc", service.CmId, service.Namespace)
	if err := s.ServiceRepo.UpdatePrivateUrl(service.ID, privateURL); err != nil {
		return 0, err
	}

	event := models.ServiceStatusEvent{
		ServiceID:   service.ID,
		Category:    models.CategoryDeploy,
		Type:        models.DeployLive,
		Message:     fmt.Sprintf("Redis deployed with max %d connections", service.MaxConnections),
		OccurredAt:  time.Now(),
		ImageTag:    version,
		TriggeredBy: triggeredBy,
	}

	if err := s.ServiceEventRepo.Create(ctx, &event); err != nil {
		return 0, err
	}

	go func() {
		notifyErr := notification.NewService(s.DB).DispatchServiceEvent(context.Background(), event)
		if notifyErr != nil {
			logger.Error("failed to dispatch service notification", "serviceId", service.ID, "type", event.Type, "error", notifyErr.Error())
		}
	}()

	return version, nil
}
