package loadbalancer

import (
	"testing"
	"time"
)

func TestCargarConfiguracionReadsBackendListAndTimeout(t *testing.T) {
	t.Setenv("LB_PORT", "9090")
	t.Setenv("BACKEND_URLS", "http://localhost:8080, http://localhost:8090, http://localhost:8100")
	t.Setenv("BACKEND1_URL", "")
	t.Setenv("BACKEND2_URL", "")
	t.Setenv("PROXY_RESPONSE_HEADER_TIMEOUT", "3s")

	config, err := CargarConfiguracion()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := len(config.URLsBackends), 3; got != want {
		t.Fatalf("backend count = %d, want %d", got, want)
	}
	if got, want := config.URLsBackends[1], "http://localhost:8090"; got != want {
		t.Fatalf("second backend = %q, want %q", got, want)
	}
	if got, want := config.ProxyResponseHeaderTimeout, 3*time.Second; got != want {
		t.Fatalf("proxy timeout = %s, want %s", got, want)
	}
}

func TestCargarConfiguracionFallsBackToTwoLegacyBackendVariables(t *testing.T) {
	t.Setenv("LB_PORT", "9090")
	t.Setenv("BACKEND_URLS", "")
	t.Setenv("BACKEND1_URL", "http://localhost:8080")
	t.Setenv("BACKEND2_URL", "http://localhost:8090")
	t.Setenv("PROXY_RESPONSE_HEADER_TIMEOUT", "")

	config, err := CargarConfiguracion()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := len(config.URLsBackends), 2; got != want {
		t.Fatalf("backend count = %d, want %d", got, want)
	}
	if got, want := config.ProxyResponseHeaderTimeout, defaultProxyResponseHeaderTimeout; got != want {
		t.Fatalf("default proxy timeout = %s, want %s", got, want)
	}
}

func TestCargarConfiguracionRejectsInvalidBackendListAndTimeout(t *testing.T) {
	t.Setenv("LB_PORT", "9090")
	t.Setenv("BACKEND_URLS", "http://localhost:8080,,http://localhost:8090")
	t.Setenv("BACKEND1_URL", "")
	t.Setenv("BACKEND2_URL", "")
	t.Setenv("PROXY_RESPONSE_HEADER_TIMEOUT", "not-a-duration")

	if _, err := CargarConfiguracion(); err == nil {
		t.Fatal("expected an error for an empty backend URL entry")
	}

	t.Setenv("BACKEND_URLS", "http://localhost:8080")
	if _, err := CargarConfiguracion(); err == nil {
		t.Fatal("expected an error for an invalid proxy timeout")
	}
}
