package kube

import (
	"cm-api/utils"
)

var logger = utils.GetLogger(nil, utils.GetLogOptions())

const CmNamespace = "cm-client"
const BuilderImage = "abhinav054/cm-builder:aws-latest-v1.1"
const GitBuilderImage = "abhinav054/cm-builder:git-latest-v1.0"
const KeyMountPath = "/root/gitconfig"
const KeyName = "id_rsa"
const BuilderServiceAccount = "kaniko-ecr"
const TargetCPUUtilizationPercentage = 80
const TargetMemoryUtilizationPercentage = 80
const AllowedMaxReplicas = 50
const BuildJobIdentifierLabel = "cm.builder.type"
const BuildJobIdentifierValue = "cm-build-job"
const BuildJobServiceIdLabel = "cm.builder.serviceid"
const ServiceNameLabel = "cm.builder.name"
const NamespaceLabel = "cm.builder.namespace"
const BuildVersionTag = "cm.buildversion.tag"
const TriggeredByLabel = "cm.triggeredby"
const ImagePullSecretName = "image-pull-secret"
const AppContainerName = "app"
const ClusterSubnets = "subnet-0991314bee4fcf6d9,subnet-019d1185a1ae45fe9,subnet-0a0243730e32697c6"
const ServiceIdLabel = "cm.builder.serviceid"
const CmManagebyValue = "cm-builder"
const CmMangebyLabel = "app.kubernetes.io/managed-by"
const CmDeploymentStatus = "cm.builder.status"
const CmAppNameLabel = "app.kubernetes.io/name"
const CmAppInstanceLabel = "app.kubernetes.io/instance"
const CmPodLogLabel = "app.kubernetes.io/cm-log"
const CmCommitLabel = "cm-builder/commit"
const DeploymentNameLabel = "cm-deployment-label"
const CmClientId = "cm-deployment-clientid"
const CmJobPodIdentifierLabel = "cm"
const CmSecretFilenameLabel = "cm-builder/filename"

const (
	// RevisionAnnotation is the revision annotation of a deployment's replica sets which records its rollout sequence
	RevisionAnnotation = "deployment.kubernetes.io/revision"
	// RevisionHistoryAnnotation maintains the history of all old revisions that a replica set has served for a deployment.
	RevisionHistoryAnnotation = "deployment.kubernetes.io/revision-history"
	// DesiredReplicasAnnotation is the desired replicas for a deployment recorded as an annotation
	// in its replica sets. Helps in separating scaling events from the rollout process and for
	// determining if the new replica set for a deployment is really saturated.
	DesiredReplicasAnnotation = "deployment.kubernetes.io/desired-replicas"
	// MaxReplicasAnnotation is the maximum replicas a deployment can have at a given point, which
	// is deployment.spec.replicas + maxSurge. Used by the underlying replica sets to estimate their
	// proportions in case the deployment has surge replicas.
	MaxReplicasAnnotation = "deployment.kubernetes.io/max-replicas"

	// RollbackRevisionNotFound is not found rollback event reason
	RollbackRevisionNotFound = "DeploymentRollbackRevisionNotFound"
	// RollbackTemplateUnchanged is the template unchanged rollback event reason
	RollbackTemplateUnchanged = "DeploymentRollbackTemplateUnchanged"
	// RollbackDone is the done rollback event reason
	RollbackDone = "DeploymentRollback"

	// Reasons for deployment conditions
	//
	// Progressing:

	// ReplicaSetUpdatedReason is added in a deployment when one of its replica sets is updated as part
	// of the rollout process.
	ReplicaSetUpdatedReason = "ReplicaSetUpdated"
	// FailedRSCreateReason is added in a deployment when it cannot create a new replica set.
	FailedRSCreateReason = "ReplicaSetCreateError"
	// NewReplicaSetReason is added in a deployment when it creates a new replica set.
	NewReplicaSetReason = "NewReplicaSetCreated"
	// FoundNewRSReason is added in a deployment when it adopts an existing replica set.
	FoundNewRSReason = "FoundNewReplicaSet"
	// NewRSAvailableReason is added in a deployment when its newest replica set is made available
	// ie. the number of new pods that have passed readiness checks and run for at least minReadySeconds
	// is at least the minimum available pods that need to run for the deployment.
	NewRSAvailableReason = "NewReplicaSetAvailable"
	// TimedOutReason is added in a deployment when its newest replica set fails to show any progress
	// within the given deadline (progressDeadlineSeconds).
	TimedOutReason = "ProgressDeadlineExceeded"
	// PausedDeployReason is added in a deployment when it is paused. Lack of progress shouldn't be
	// estimated once a deployment is paused.
	PausedDeployReason = "DeploymentPaused"
	// ResumedDeployReason is added in a deployment when it is resumed. Useful for not failing accidentally
	// deployments that paused amidst a rollout and are bounded by a deadline.
	ResumedDeployReason = "DeploymentResumed"
	//
	// Available:

	// MinimumReplicasAvailable is added in a deployment when it has its minimum replicas required available.
	MinimumReplicasAvailable = "MinimumReplicasAvailable"
	// MinimumReplicasUnavailable is added in a deployment when it doesn't have the minimum required replicas
	// available.
	MinimumReplicasUnavailable = "MinimumReplicasUnavailable"
)
