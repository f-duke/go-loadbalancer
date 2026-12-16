package loadbalancer

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func backendForTest(t *testing.T, server *httptest.Server) backend {
	t.Helper()
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	return backend{
		url:     server.URL,
		healthy: true,
		proxy:   httputil.NewSingleHostReverseProxy(target),
	}
}

func TestBalancerRoundRobinAndHealthSelection(t *testing.T) {
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "first")
	}))
	defer first.Close()
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "second")
	}))
	defer second.Close()

	balancer := &Balancer{backends: []backend{
		backendForTest(t, first),
		backendForTest(t, second),
	}}

	for _, want := range []string{"first", "second", "first", "second"} {
		recorder := httptest.NewRecorder()
		balancer.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if got := recorder.Body.String(); got != want {
			t.Fatalf("response = %q, want %q", got, want)
		}
	}

	balancer.mu.Lock()
	balancer.backends[0].healthy = false
	balancer.mu.Unlock()

	recorder := httptest.NewRecorder()
	balancer.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := recorder.Body.String(); got != "second" {
		t.Fatalf("response with one unhealthy backend = %q, want %q", got, "second")
	}

	balancer.mu.Lock()
	balancer.backends[1].healthy = false
	balancer.mu.Unlock()

	recorder = httptest.NewRecorder()
	balancer.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status with no healthy backend = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}

func TestBalancerRoundRobinIsSafeForConcurrentRequests(t *testing.T) {
	var firstRequests, secondRequests atomic.Int32
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		firstRequests.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer first.Close()
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		secondRequests.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer second.Close()

	balancer := &Balancer{backends: []backend{
		backendForTest(t, first),
		backendForTest(t, second),
	}}

	const requestCount = 40
	var workers sync.WaitGroup
	for range requestCount {
		workers.Add(1)
		go func() {
			defer workers.Done()
			recorder := httptest.NewRecorder()
			balancer.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
			if recorder.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
		}()
	}
	workers.Wait()

	if got := firstRequests.Load(); got != requestCount/2 {
		t.Errorf("first backend requests = %d, want %d", got, requestCount/2)
	}
	if got := secondRequests.Load(); got != requestCount/2 {
		t.Errorf("second backend requests = %d, want %d", got, requestCount/2)
	}
}

func TestHealthCheckUpdatesBackendStatus(t *testing.T) {
	var status atomic.Int32
	status.Store(http.StatusOK)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(int(status.Load()))
	}))
	defer server.Close()

	balancer := &Balancer{backends: []backend{backendForTest(t, server)}}
	client := &http.Client{Timeout: healthCheckTimeout}

	checkBackends(context.Background(), balancer, client)
	if !balancer.backends[0].healthy {
		t.Fatal("backend should be healthy after a 200 response")
	}

	status.Store(http.StatusServiceUnavailable)
	checkBackends(context.Background(), balancer, client)
	if balancer.backends[0].healthy {
		t.Fatal("backend should be unhealthy after a 503 response")
	}

	status.Store(http.StatusOK)
	checkBackends(context.Background(), balancer, client)
	if !balancer.backends[0].healthy {
		t.Fatal("backend should recover after a 200 response")
	}
}

func TestPrepararBalanceadorRejectsInvalidBackendURL(t *testing.T) {
	_, err := PrepararBalanceador(Config{
		URLsBackends:               []string{"ftp://localhost:8080"},
		ProxyResponseHeaderTimeout: time.Second,
	})
	if err == nil {
		t.Fatal("expected invalid backend URL to return an error")
	}
}

func TestBalancerAppliesProxyResponseHeaderTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	balancer, err := PrepararBalanceador(Config{
		URLsBackends:               []string{server.URL},
		ProxyResponseHeaderTimeout: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	balancer.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadGateway)
	}
}

func TestPrepararBalanceadorAcceptsMoreThanTwoBackends(t *testing.T) {
	servers := make([]*httptest.Server, 3)
	urls := make([]string, len(servers))
	for i := range servers {
		servers[i] = httptest.NewServer(http.NotFoundHandler())
		defer servers[i].Close()
		urls[i] = servers[i].URL
	}

	balancer, err := PrepararBalanceador(Config{
		URLsBackends:               urls,
		ProxyResponseHeaderTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(balancer.backends); got != len(servers) {
		t.Fatalf("backend count = %d, want %d", got, len(servers))
	}
}
