package store

import (
	"encoding/json"
	"os"
	"sync"

	"k8s-scratch/pkg/api"
)

// Store 简单的键值存储（etcd 简化版），支持 watch
type Store struct {
	mu      sync.RWMutex
	pods   map[string]*api.Pod
	nodes  map[string]*api.Node
	deployments map[string]*api.Deployment

	// 用于 controller/scheduler 的 watch（简化：轮询替代）
	watchers []Watcher
}

type Watcher interface {
	OnPodChange(event string, pod *api.Pod)
	OnDeploymentChange(event string, dep *api.Deployment)
}

func NewStore() *Store {
	return &Store{
		pods:       make(map[string]*api.Pod),
		nodes:      make(map[string]*api.Node),
		deployments: make(map[string]*api.Deployment),
		watchers:   nil,
	}
}

// Pods
func (s *Store) SavePod(pod *api.Pod) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, existed := s.pods[pod.ID]
	s.pods[pod.ID] = pod.DeepCopy()
	event := "ADDED"
	if existed {
		event = "MODIFIED"
	}
	s.notifyPod(event, pod)
}

func (s *Store) GetPod(id string) (*api.Pod, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pods[id]
	if !ok || p == nil {
		return nil, false
	}
	return p.DeepCopy(), true
}

func (s *Store) ListPods() []*api.Pod {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*api.Pod, 0, len(s.pods))
	for _, p := range s.pods {
		out = append(out, p.DeepCopy())
	}
	return out
}

func (s *Store) ListPodsByNode(node string) []*api.Pod {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*api.Pod
	for _, p := range s.pods {
		if p.Node == node {
			out = append(out, p.DeepCopy())
		}
	}
	return out
}

func (s *Store) ListPodsByDeployment(deploymentID string) []*api.Pod {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*api.Pod
	for _, p := range s.pods {
		if p.OwnerDeploymentID == deploymentID {
			out = append(out, p.DeepCopy())
		}
	}
	return out
}

func (s *Store) DeletePod(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pods[id]
	if !ok {
		return false
	}
	delete(s.pods, id)
	s.notifyPod("DELETED", p)
	return true
}

// Nodes
func (s *Store) SaveNode(node *api.Node) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nodes[node.Name] = node
}

func (s *Store) GetNode(name string) (*api.Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.nodes[name]
	if !ok || n == nil {
		return nil, false
	}
	return n, true
}

func (s *Store) ListNodes() []*api.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*api.Node, 0, len(s.nodes))
	for _, n := range s.nodes {
		out = append(out, n)
	}
	return out
}

// Deployments
func (s *Store) SaveDeployment(d *api.Deployment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deployments[d.ID] = d
	s.notifyDeployment("ADDED", d)
}

func (s *Store) GetDeployment(id string) (*api.Deployment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.deployments[id]
	if !ok || d == nil {
		return nil, false
	}
	return d, true
}

func (s *Store) ListDeployments() []*api.Deployment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*api.Deployment, 0, len(s.deployments))
	for _, d := range s.deployments {
		out = append(out, d)
	}
	return out
}

func (s *Store) DeleteDeployment(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.deployments[id]
	if !ok {
		return false
	}
	delete(s.deployments, id)
	s.notifyDeployment("DELETED", d)
	return true
}

// Watchers
func (s *Store) RegisterWatcher(w Watcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.watchers = append(s.watchers, w)
}

func (s *Store) notifyPod(event string, pod *api.Pod) {
	for _, w := range s.watchers {
		w.OnPodChange(event, pod.DeepCopy())
	}
}

func (s *Store) notifyDeployment(event string, dep *api.Deployment) {
	for _, w := range s.watchers {
		w.OnDeploymentChange(event, dep)
	}
}

// 序列化用于持久化（可选）
func (s *Store) Snapshot() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data := struct {
		Pods        map[string]*api.Pod        `json:"pods"`
		Nodes       map[string]*api.Node       `json:"nodes"`
		Deployments map[string]*api.Deployment `json:"deployments"`
	}{
		Pods:        s.pods,
		Nodes:       s.nodes,
		Deployments: s.deployments,
	}
	return json.Marshal(data)
}

// SaveToFile 将当前状态写入文件（供 CLI 与 control plane 共享状态）
func (s *Store) SaveToFile(path string) error {
	data, err := s.Snapshot()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// LoadFromFile 从文件加载状态；若文件不存在则返回空 Store
func (s *Store) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var state struct {
		Pods        map[string]*api.Pod        `json:"pods"`
		Nodes       map[string]*api.Node       `json:"nodes"`
		Deployments map[string]*api.Deployment `json:"deployments"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if state.Pods != nil {
		s.pods = state.Pods
	}
	if state.Nodes != nil {
		s.nodes = state.Nodes
	}
	if state.Deployments != nil {
		s.deployments = state.Deployments
	}
	return nil
}
