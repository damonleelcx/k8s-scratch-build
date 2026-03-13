package controller

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"

	"k8s-scratch/pkg/api"
	"k8s-scratch/pkg/store"
)

// ReplicaController 确保 Deployment 的副本数与期望一致（reconciliation loop）
type ReplicaController struct {
	store *store.Store
	mu    sync.Mutex
}

func NewReplicaController(store *store.Store) *ReplicaController {
	return &ReplicaController{store: store}
}

func (c *ReplicaController) Run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		c.reconcile()
	}
}

func (c *ReplicaController) reconcile() {
	c.mu.Lock()
	defer c.mu.Unlock()

	deployments := c.store.ListDeployments()
	for _, dep := range deployments {
		pods := c.store.ListPodsByDeployment(dep.ID)
		running := 0
		for _, p := range pods {
			if p.Status == api.PodRunning || p.Status == api.PodPending {
				running++
			}
		}
		desired := dep.Replicas
		if running < desired {
			toCreate := desired - running
			for i := 0; i < toCreate; i++ {
				c.createPodForDeployment(dep)
			}
		} else if running > desired {
			toDelete := running - desired
			deleted := 0
			for _, p := range pods {
				if deleted >= toDelete {
					break
				}
				if p.Status == api.PodRunning || p.Status == api.PodPending {
					c.store.DeletePod(p.ID)
					deleted++
					log.Printf("[ReplicaController] scaled down pod %s (deployment %s)", p.Name, dep.Name)
				}
			}
		}
	}
}

func (c *ReplicaController) createPodForDeployment(dep *api.Deployment) {
	name := fmt.Sprintf("%s-%s", dep.Name, uuid.New().String()[:8])
	pod := &api.Pod{
		ID:                uuid.New().String(),
		Name:              name,
		Image:             dep.Image,
		Status:            api.PodPending,
		CreatedAt:         time.Now(),
		OwnerDeploymentID: dep.ID,
	}
	c.store.SavePod(pod)
	log.Printf("[ReplicaController] created pod %s for deployment %s (replicas=%d)", name, dep.Name, dep.Replicas)
}
