package plugin

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

func TestDetectEndpointSameOriginAndProbing(t *testing.T) {
	var evilHits atomic.Int32
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		evilHits.Add(1)
	}))
	defer evil.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jenkins/api/json" {
			w.Header().Set("X-Jenkins", "2.479.1")
			w.WriteHeader(http.StatusForbidden) // Jenkins emits X-Jenkins even on 403.
			return
		}
		if r.URL.Path == "/api/json" {
			http.Redirect(w, r, evil.URL+"/steal", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	parsed, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(parsed.Port())

	var lc lifecycleParams
	lc.Connection.Host = parsed.Hostname()
	lc.Connection.Port = port
	lc.Connection.ExternalConfig = map[string]any{
		"scheme":       "http",
		"context_path": "/",
	}

	res, err := detectEndpoint(lc)
	if err != nil {
		t.Fatalf("detectEndpoint error: %v", err)
	}
	if evilHits.Load() != 0 {
		t.Fatalf("cross-origin redirect must never be hit during detect-endpoint, got %d", evilHits.Load())
	}
	if ok, _ := res["success"].(bool); !ok {
		t.Fatalf("expected detectEndpoint success, got: %+v", res)
	}
	fv, _ := res["fieldValues"].(map[string]any)
	if fv["context_path"] != "/jenkins" || fv["scheme"] != "http" {
		t.Fatalf("unexpected fieldValues: %+v", fv)
	}
}

func TestConnectionLifecycleAndRuntimeTunnelOverride(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/json" {
			w.Header().Set("X-Jenkins", "2.492.1")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"mode":"NORMAL","quietingDown":false,"numExecutors":2}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	parsed, _ := url.Parse(srv.URL)
	tunnelPort, _ := strconv.Atoi(parsed.Port())

	h := NewHandler()
	params := map[string]any{
		"connection": map[string]any{
			"id":       "conn-1",
			"name":     "CI",
			"host":     "unreachable-internal.example.com",
			"port":     443,
			"username": "ci-bot",
			"external_config": map[string]any{
				"scheme":       "http",
				"context_path": "/",
			},
			"connection_secrets": map[string]any{
				"api_token": "tok-abc-123",
			},
		},
		"runtime": map[string]any{
			"host": parsed.Hostname(),
			"port": tunnelPort,
		},
	}

	testRes, apiErr := h.Dispatch("connection/test", params, nil)
	if apiErr != nil {
		t.Fatalf("connection/test error: %v", apiErr)
	}
	if ok, _ := testRes.(map[string]any)["success"].(bool); !ok {
		t.Fatalf("connection/test expected success, got %+v", testRes)
	}

	var notified atomic.Int32
	connRes, apiErr := h.Dispatch("connection/connect", params, func(name string, _ any) {
		if name == "jenkins/connectionChanged" {
			notified.Add(1)
		}
	})
	if apiErr != nil || notified.Load() != 1 {
		t.Fatalf("connection/connect failed: res=%+v err=%v notified=%d", connRes, apiErr, notified.Load())
	}

	stRes, apiErr := h.Dispatch("jenkins/status", map[string]any{"connectionId": "conn-1"}, nil)
	if apiErr != nil {
		t.Fatalf("jenkins/status error: %v", apiErr)
	}
	st, ok := stRes.(jenkins.ConnectionStatus)
	if !ok || !st.Connected || st.JenkinsVersion != "2.492.1" {
		t.Fatalf("unexpected jenkins/status: %#v", stRes)
	}
	if !strings.Contains(st.BaseURL, parsed.Host) {
		t.Fatalf("expected runtime tunnel override %s in BaseURL, got %s", parsed.Host, st.BaseURL)
	}

	if _, apiErr := h.Dispatch("connection/disconnect", map[string]any{"connectionId": "conn-1"}, nil); apiErr != nil {
		t.Fatalf("disconnect failed: %v", apiErr)
	}
	if _, apiErr := h.Dispatch("jenkins/status", map[string]any{"connectionId": "conn-1"}, nil); apiErr == nil {
		t.Fatal("expected ErrNoSession after disconnect")
	}
}
