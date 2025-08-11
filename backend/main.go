package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

func getConfig() (*rest.Config, error) {
	kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, err
	}

	return config, nil
}

func handleRequests(apiURL *url.URL, transport http.RoundTripper, beakerToken string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		proxyURL := apiURL.String() + r.URL.Path
		if r.URL.RawQuery != "" {
			proxyURL += "?" + r.URL.RawQuery
		}

		req, err := http.NewRequest(r.Method, proxyURL, r.Body)
		if err != nil {
			fmt.Println("Error while making new Request", err)
		}

		req.Header = r.Header.Clone()
		if beakerToken != "" {
			req.Header.Set("Authorization", "Bearer "+beakerToken)
		}

		resp, err := transport.RoundTrip(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}

func main() {

	config, err := getConfig()
	if err != nil {
		log.Fatalf("Error while getting config:", err)
	}
	u := config.Host
	u = strings.TrimSpace(u)
	apiURL, err := url.Parse(config.Host)
	if err != nil {
		log.Fatalf("Invalid API URL: %v", err)
	}

	// Create transport with TLS/auth support
	transport, err := rest.TransportFor(config)
	if err != nil {
		log.Fatalf("Error creating transport: %v", err)
	}

	http.HandleFunc("/", handleRequests(apiURL, transport, config.BearerToken))

	log.Println("Proxy running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
