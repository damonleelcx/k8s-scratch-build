package scheduler

import (
	"log"
	"sync"
	"time"

	"k8s-scratch/pkg/api"
	"k8s-scratch/pkg/store"
)

// Scheduler 将未调度的 Pod 分配到节点（Best Fit：选可用资源最多的节点）
type Scheduler struct {
	store *store.Store
	mu    sync.Mutex
}

func New(store *store.Store) *Scheduler {
	return &Scheduler{store: store}
}

// Run 持续扫描 Pending 且未分配 Node 的 Pod，并调度
func (s *Scheduler) Run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		s.tick()
	}
}

func (s *Scheduler) tick() {
	s.mu.Lock()
	defer s.mu.Unlock()

	nodes := s.store.ListNodes()
	if len(nodes) == 0 {
		return
	}

	pods := s.store.ListPods()
	for _, p := range pods {
		if p.Status != api.PodPending || p.Node != "" {
			continue
		}
		node := s.selectNode(p, nodes)
		if node == "" {
			log.Printf("[Scheduler] no node for pod %s", p.Name)
			continue
		}
		p.Node = node
		s.store.SavePod(p)
		log.Printf("[Scheduler] scheduled pod %s -> %s", p.Name, node)
	}
}

// selectNode Best Fit: 选 CPU 空闲最多的节点（简化：不扣减资源，仅选一个）
func (s *Scheduler) selectNode(pod *api.Pod, nodes []*api.Node) string {
	var best *api.Node
	for _, n := range nodes {
		if n.Status != api.NodeReady {
			continue
		}
		if best == nil || n.Allocatable.CPU > best.Allocatable.CPU {
			best = n
		}
	}
	if best == nil {
		return ""
	}
	return best.Name
}
