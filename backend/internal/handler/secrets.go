package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	handler "github.com/upsaurav12/kubeMan/internal/handler"
)

func (s *handler.Server) HandleSecretsList(w http.ResponseWriter, r *http.Request) {
	secret, err := s.clientset.CoreV1().Secrets("default").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		fmt.Println("Error while getting secrets list: ", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(secret)
}
