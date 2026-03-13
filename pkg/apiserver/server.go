package apiserver

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"k8s-scratch/pkg/api"
	"k8s-scratch/pkg/store"
)

type Server struct {
	store *store.Store
	srv   *http.Server
}

func New(store *store.Store, addr string) *Server {
	r := mux.NewRouter()
	s := &Server{store: store}
	// Pods
	r.HandleFunc("/api/v1/pods", s.listPods).Methods("GET")
	r.HandleFunc("/api/v1/pods", s.createPod).Methods("POST")
	r.HandleFunc("/api/v1/pods/{id}", s.getPod).Methods("GET")
	r.HandleFunc("/api/v1/pods/{id}", s.deletePod).Methods("DELETE")
	// Nodes
	r.HandleFunc("/api/v1/nodes", s.listNodes).Methods("GET")
	r.HandleFunc("/api/v1/nodes", s.createNode).Methods("POST")
	r.HandleFunc("/api/v1/nodes/{name}", s.getNode).Methods("GET")
	// Deployments
	r.HandleFunc("/api/v1/deployments", s.listDeployments).Methods("GET")
	r.HandleFunc("/api/v1/deployments", s.createDeployment).Methods("POST")
	r.HandleFunc("/api/v1/deployments/{id}", s.getDeployment).Methods("GET")
	r.HandleFunc("/api/v1/deployments/{id}", s.deleteDeployment).Methods("DELETE")

	s.srv = &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	return s
}

func (s *Server) Start() error {
	return s.srv.ListenAndServe()
}

func (s *Server) listPods(w http.ResponseWriter, r *http.Request) {
	pods := s.store.ListPods()
	writeJSON(w, http.StatusOK, pods)
}

func (s *Server) createPod(w http.ResponseWriter, r *http.Request) {
	var req api.CreatePodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" || req.Image == "" {
		writeError(w, http.StatusBadRequest, "name and image required")
		return
	}
	pod := &api.Pod{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Image:     req.Image,
		Status:    api.PodPending,
		CreatedAt: time.Now(),
	}
	s.store.SavePod(pod)
	writeJSON(w, http.StatusCreated, pod)
}

func (s *Server) getPod(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	pod, ok := s.store.GetPod(id)
	if !ok {
		writeError(w, http.StatusNotFound, "pod not found")
		return
	}
	writeJSON(w, http.StatusOK, pod)
}

func (s *Server) deletePod(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if !s.store.DeletePod(id) {
		writeError(w, http.StatusNotFound, "pod not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listNodes(w http.ResponseWriter, r *http.Request) {
	nodes := s.store.ListNodes()
	writeJSON(w, http.StatusOK, nodes)
}

func (s *Server) createNode(w http.ResponseWriter, r *http.Request) {
	var node api.Node
	if err := json.NewDecoder(r.Body).Decode(&node); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if node.Name == "" {
		writeError(w, http.StatusBadRequest, "node name required")
		return
	}
	if node.Capacity.CPU == 0 {
		node.Capacity.CPU = 4000
	}
	if node.Capacity.Memory == 0 {
		node.Capacity.Memory = 8192
	}
	node.Allocatable = node.Capacity
	node.Status = api.NodeReady
	s.store.SaveNode(&node)
	writeJSON(w, http.StatusCreated, node)
}

func (s *Server) getNode(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	node, ok := s.store.GetNode(name)
	if !ok {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) listDeployments(w http.ResponseWriter, r *http.Request) {
	deps := s.store.ListDeployments()
	writeJSON(w, http.StatusOK, deps)
}

func (s *Server) createDeployment(w http.ResponseWriter, r *http.Request) {
	var req api.CreateDeploymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" || req.Image == "" {
		writeError(w, http.StatusBadRequest, "name and image required")
		return
	}
	if req.Replicas <= 0 {
		req.Replicas = 1
	}
	dep := &api.Deployment{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Image:     req.Image,
		Replicas:  req.Replicas,
		CreatedAt: time.Now(),
	}
	s.store.SaveDeployment(dep)
	writeJSON(w, http.StatusCreated, dep)
}

func (s *Server) getDeployment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	dep, ok := s.store.GetDeployment(id)
	if !ok {
		writeError(w, http.StatusNotFound, "deployment not found")
		return
	}
	writeJSON(w, http.StatusOK, dep)
}

func (s *Server) deleteDeployment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if !s.store.DeleteDeployment(id) {
		writeError(w, http.StatusNotFound, "deployment not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
