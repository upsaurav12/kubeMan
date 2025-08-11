package internal

import (
	"encoding/json"
	"net/http"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type Server struct {
	clientset *kubernetes.Clientset
}

func NewServer(cs *kubernetes.Clientset) *Server {
	return &Server{
		clientset: cs,
	}
}

func (s *Server) handleSecrets(w http.ResponseWriter, r *http.Request) {
	ns := r.URL.Query().Get("namespace")
	if ns == "" {
		ns = "default"
	}
	secrets, err := s.clientset.CoreV1().Secrets(ns).List(r.Context(), metav1.ListOptions{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(secrets.Items)
}

func (s *Server) ListenAndServe(addr string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/secrets", s.handleSecrets)
	return http.ListenAndServe(addr, mux)
}
