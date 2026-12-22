package loadbalancer

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
	"time"
)

func TestServeHTTPAlternatesBetweenAliveBackends(t *testing.T) {
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "first")
	}))
	defer first.Close()

	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "second")
	}))
	defer second.Close()

	firstURL, err := url.Parse(first.URL)
	if err != nil {
		t.Fatalf("parse first backend URL: %v", err)
	}
	secondURL, err := url.Parse(second.URL)
	if err != nil {
		t.Fatalf("parse second backend URL: %v", err)
	}

	balancer := &Balancer{Backends: []Backend{
		{URL: firstURL, isAlive: true, Proxy: newTestProxy(firstURL)},
		{URL: secondURL, isAlive: true, Proxy: newTestProxy(secondURL)},
	}}

	for i, expected := range []string{"first", "second", "first"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		balancer.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("request %d returned status %d", i+1, recorder.Code)
		}
		if recorder.Body.String() != expected {
			t.Fatalf("request %d returned %q, want %q", i+1, recorder.Body.String(), expected)
		}
	}
}

func TestServeHTTPSkipsDeadBackends(t *testing.T) {
	aliveServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "alive")
	}))
	defer aliveServer.Close()

	aliveURL, err := url.Parse(aliveServer.URL)
	if err != nil {
		t.Fatalf("parse alive backend URL: %v", err)
	}
	balancer := &Balancer{Backends: []Backend{
		{URL: aliveURL, isAlive: false, Proxy: newTestProxy(aliveURL)},
		{URL: aliveURL, isAlive: true, Proxy: newTestProxy(aliveURL)},
	}}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	balancer.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || recorder.Body.String() != "alive" {
		t.Fatalf("returned status %d and body %q", recorder.Code, recorder.Body.String())
	}
}

func TestServeHTTPReturns503WhenNoBackendIsAlive(t *testing.T) {
	balancer := &Balancer{Backends: []Backend{{isAlive: false}}}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	balancer.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("returned status %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}

func TestChequearBackendUpdatesAliveState(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantAlive  bool
	}{
		{name: "200 marks backend alive", statusCode: http.StatusOK, wantAlive: true},
		{name: "302 marks backend alive", statusCode: http.StatusFound, wantAlive: true},
		{name: "500 marks backend dead", statusCode: http.StatusInternalServerError, wantAlive: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/health" {
					t.Errorf("health check path = %q, want %q", r.URL.Path, "/health")
				}
				if r.Method != http.MethodGet {
					t.Errorf("health check method = %q, want %q", r.Method, http.MethodGet)
				}
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			backendURL, err := url.Parse(server.URL)
			if err != nil {
				t.Fatalf("parse backend URL: %v", err)
			}

			balancer := &Balancer{Backends: []Backend{
				{URL: backendURL, isAlive: !tt.wantAlive, Proxy: newTestProxy(backendURL)},
			}}

			chequearBackend(server.Client(), balancer, 0)

			balancer.mu.Lock()
			gotAlive := balancer.Backends[0].isAlive
			balancer.mu.Unlock()

			if gotAlive != tt.wantAlive {
				t.Fatalf("isAlive = %v, want %v", gotAlive, tt.wantAlive)
			}
		})
	}
}

func TestChequearBackendMarksUnreachableBackendDead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	backendURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse backend URL: %v", err)
	}
	server.Close()

	balancer := &Balancer{Backends: []Backend{
		{URL: backendURL, isAlive: true, Proxy: newTestProxy(backendURL)},
	}}

	chequearBackend(&http.Client{Timeout: time.Second}, balancer, 0)

	balancer.mu.Lock()
	gotAlive := balancer.Backends[0].isAlive
	balancer.mu.Unlock()

	if gotAlive {
		t.Fatal("unreachable backend isAlive = true, want false")
	}
}

func TestCargarConfiguracionValidaEsquemaHTTP(t *testing.T) {
	tests := []struct {
		name    string
		backend string
		wantErr bool
	}{
		{name: "HTTP valido", backend: "http://localhost:8080"},
		{name: "HTTPS valido", backend: "https://backend.example.com"},
		{name: "FTP invalido", backend: "ftp://localhost:8080", wantErr: true},
		{name: "Sin esquema", backend: "localhost:8080", wantErr: true},
		{name: "Sin host", backend: "http:///ruta", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LB_PORT", "9090")
			t.Setenv("BACKEND_URLS", tt.backend+",http://localhost:8090")

			_, err := CargarConfiguracion()

			if tt.wantErr && err == nil {
				t.Fatalf("CargarConfiguracion aceptó la URL inválida %q", tt.backend)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("CargarConfiguracion rechazó la URL válida %q: %v", tt.backend, err)
			}
		})
	}
}

func TestCargarConfiguracionLeeMultiplesBackends(t *testing.T) {
	t.Setenv("LB_PORT", "9090")
	t.Setenv("BACKEND_URLS", "http://localhost:8080, http://localhost:8090 , http://localhost:8091,")

	cfg, err := CargarConfiguracion()
	if err != nil {
		t.Fatalf("CargarConfiguracion devolvió error: %v", err)
	}

	want := []string{
		"http://localhost:8080",
		"http://localhost:8090",
		"http://localhost:8091",
	}
	if len(cfg.URLsBackends) != len(want) {
		t.Fatalf("len(URLsBackends) = %d, want %d", len(cfg.URLsBackends), len(want))
	}
	for i := range want {
		if cfg.URLsBackends[i] != want[i] {
			t.Fatalf("URLsBackends[%d] = %q, want %q", i, cfg.URLsBackends[i], want[i])
		}
	}
}

func TestCargarConfiguracionFallaSinBackends(t *testing.T) {
	t.Setenv("LB_PORT", "9090")
	t.Setenv("BACKEND_URLS", "")

	if _, err := CargarConfiguracion(); err == nil {
		t.Fatal("CargarConfiguracion aceptó una lista de backends vacía")
	}
}

func TestCargarConfiguracionFallaSinPuerto(t *testing.T) {
	t.Setenv("LB_PORT", "")
	t.Setenv("BACKEND_URLS", "http://localhost:8080")

	if _, err := CargarConfiguracion(); err == nil {
		t.Fatal("CargarConfiguracion aceptó LB_PORT vacío")
	}
}

func TestPrepararBalanceadorCreaUnBackendPorURL(t *testing.T) {
	cfg := Config{
		PuertoBalanceador: "9090",
		URLsBackends: []string{
			"http://localhost:8080",
			"http://localhost:8090",
			"http://localhost:8091",
		},
	}

	balancer := PrepararBalanceador(cfg)

	if len(balancer.Backends) != len(cfg.URLsBackends) {
		t.Fatalf("len(Backends) = %d, want %d", len(balancer.Backends), len(cfg.URLsBackends))
	}
	for i, backend := range balancer.Backends {
		if backend.URL == nil {
			t.Fatalf("Backends[%d].URL es nil", i)
		}
		if backend.URL.String() != cfg.URLsBackends[i] {
			t.Fatalf("Backends[%d].URL = %q, want %q", i, backend.URL.String(), cfg.URLsBackends[i])
		}
		if backend.Proxy == nil {
			t.Fatalf("Backends[%d].Proxy es nil", i)
		}
		if backend.isAlive {
			t.Fatalf("Backends[%d].isAlive = true, want false inicialmente", i)
		}
	}
}

func newTestProxy(target *url.URL) *httputil.ReverseProxy {
	return httputil.NewSingleHostReverseProxy(target)
}
