package nodeagent

import (
	"context"
	"log"
	"sync"
	"time"

	"k8s-scratch/pkg/api"
	"k8s-scratch/pkg/store"
)

// PodRunner 运行单个 Pod 的接口（由 runtime 实现）
type PodRunner interface {
	Run(ctx context.Context, pod *api.Pod) (containerID string, err error)
	Stop(ctx context.Context, containerID string) error
	Remove(ctx context.Context, containerID string) error
}

// Agent 节点代理：拉取分配给本节点的 Pod，并确保容器在运行
type Agent struct {
	NodeName string
	store    *store.Store
	runtime  PodRunner
	mu       sync.Mutex
}

func New(nodeName string, store *store.Store, run PodRunner) *Agent {
	return &Agent{NodeName: nodeName, store: store, runtime: run}
}

func (a *Agent) Run(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.sync(ctx)
		}
	}
}

func (a *Agent) sync(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()

	pods := a.store.ListPodsByNode(a.NodeName)
	for _, p := range pods {
		switch p.Status {
		case api.PodPending:
			a.startPod(ctx, p)
		case api.PodRunning:
			// 可选：检查容器是否还活着
		default:
			// Succeeded/Failed 不处理
		}
	}
}

func (a *Agent) startPod(ctx context.Context, p *api.Pod) {
	cid, err := a.runtime.Run(ctx, p)
	if err != nil {
		log.Printf("[NodeAgent %s] run pod %s: %v", a.NodeName, p.Name, err)
		p.Status = api.PodFailed
		a.store.SavePod(p)
		return
	}
	p.ContainerID = cid
	p.Status = api.PodRunning
	a.store.SavePod(p)
	log.Printf("[NodeAgent %s] started pod %s container %s", a.NodeName, p.Name, cid)
}
