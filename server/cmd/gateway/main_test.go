package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbe(t *testing.T) {
	for status, healthy := range map[int]bool{
		http.StatusOK:                  true,
		http.StatusServiceUnavailable:  true, // a dependency is down, the gateway is not
		http.StatusInternalServerError: false,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				t.Errorf("probed %s", r.URL.Path)
			}
			w.WriteHeader(status)
		}))
		err := probe(server.Listener.Addr().String())
		server.Close()
		if (err == nil) != healthy {
			t.Errorf("status %d: error %v", status, err)
		}
	}
}

func TestProbeWithoutGateway(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	addr := server.Listener.Addr().String()
	server.Close()
	if probe(addr) == nil {
		t.Error("a gateway that does not listen is healthy")
	}
}
