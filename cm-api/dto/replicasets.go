package dto

import (
	"cm-api/models"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

type ReplicaSetRevision struct {
	Name            string
	Revision        int64
	DisplayRevision string
	Labels          map[string]string
	UID             types.UID
	UpdateAt        *metav1.Time
}

type PodDTO struct {
	Name      string          `json:"name"`
	Phase     corev1.PodPhase `json:"phase"`
	Reason    string          `json:"reason,omitempty"`
	Message   string          `json:"message,omitempty"`
	NodeName  string          `json:"nodeName,omitempty"`
	StartTime *metav1.Time    `json:"startTime,omitempty"`
}

type DeploymentRevisionDTO struct {
	Version    string                  `json:"version"`
	IsLive     models.ReplicaSetStatus `json:"isLive"`
	UpdateTime time.Time               `json:"update_time,omitempty"`
	Labels     map[string]string       `json:"labels"`
	Pods       []PodDTO                `json:"pods,omitempty"`
}
