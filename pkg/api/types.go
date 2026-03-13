package api

import (
	"encoding/json"
	"time"
)

// Pod 表示一个最小调度单元（类似 K8s Pod）
type Pod struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Image            string    `json:"image"`
	Node             string    `json:"node,omitempty"`       // 调度到的节点
	Status           PodStatus `json:"status"`               // Pending, Running, Succeeded, Failed
	CreatedAt        time.Time `json:"createdAt,omitempty"`
	ContainerID      string    `json:"containerId,omitempty"` // Docker 容器 ID
	OwnerDeploymentID string   `json:"ownerDeploymentId,omitempty"`
}

type PodStatus string

const (
	PodPending   PodStatus = "Pending"
	PodRunning   PodStatus = "Running"
	PodSucceeded PodStatus = "Succeeded"
	PodFailed    PodStatus = "Failed"
)

// Node 表示一个工作节点
type Node struct {
	Name      string            `json:"name"`
	Address   string            `json:"address"`
	Capacity  ResourceCapacity  `json:"capacity"`
	Allocatable ResourceCapacity `json:"allocatable"`
	Status    NodeStatus       `json:"status"`
	Labels    map[string]string `json:"labels,omitempty"`
}

type NodeStatus string

const (
	NodeReady    NodeStatus = "Ready"
	NodeNotReady NodeStatus = "NotReady"
)

type ResourceCapacity struct {
	CPU    int64 `json:"cpu"`    // 毫核
	Memory int64 `json:"memory"` // MiB
}

// Deployment 表示期望的副本集（类似 K8s Deployment/ReplicaSet）
type Deployment struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Image     string    `json:"image"`
	Replicas  int       `json:"replicas"`
	Selector  map[string]string `json:"selector,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}

// CreatePodRequest 创建 Pod 的请求体
type CreatePodRequest struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// CreateDeploymentRequest 创建 Deployment 的请求体
type CreateDeploymentRequest struct {
	Name     string `json:"name"`
	Image    string `json:"image"`
	Replicas int    `json:"replicas"`
}

// Event 用于 watch 机制（简化版）
type Event struct {
	Type string          `json:"type"` // ADDED, MODIFIED, DELETED
	Obj  json.RawMessage `json:"obj"`
}

func (p *Pod) DeepCopy() *Pod {
	if p == nil {
		return nil
	}
	return &Pod{
		ID:                p.ID,
		Name:              p.Name,
		Image:             p.Image,
		Node:              p.Node,
		Status:            p.Status,
		CreatedAt:         p.CreatedAt,
		ContainerID:       p.ContainerID,
		OwnerDeploymentID: p.OwnerDeploymentID,
	}
}
