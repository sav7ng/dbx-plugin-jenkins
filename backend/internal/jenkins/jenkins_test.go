package jenkins

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBuildBaseURL(t *testing.T) {
	cases := []struct {
		name        string
		scheme      string
		host        string
		port        int
		contextPath string
		want        string
		wantErr     bool
	}{
		{"empty scheme defaults to https 443", "", "jenkins.example.com", 0, "/", "https://jenkins.example.com", false},
		{"explicit https 443 root", "https", "jenkins.example.com", 443, "/", "https://jenkins.example.com", false},
		{"http custom port and subpath", "http", "127.0.0.1", 8080, "jenkins/", "http://127.0.0.1:8080/jenkins", false},
		{"pasted full job URL stripped", "http", "https://ci.example.com:8443/jenkins/job/order-api/12/console", 80, "/", "https://ci.example.com:8443/jenkins", false},
		{"pasted login URL stripped", "https", "http://ci.example.com:9090/login", 443, "/", "http://ci.example.com:9090", false},
		{"host with port", "http", "localhost:8080", 443, "/", "http://localhost:8080", false},
		{"empty host rejected", "https", "", 443, "/", "", true},
		{"bad scheme rejected", "ftp", "jenkins.example.com", 21, "/", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildBaseURL(tc.scheme, tc.host, tc.port, tc.contextPath)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEncodeJobPath(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"single job", "order-api", "/job/order-api", false},
		{"nested folders", "prod/backend/order-api", "/job/prod/job/backend/job/order-api", false},
		{"trimmed slashes", "/prod/order-api/", "/job/prod/job/order-api", false},
		{"spaces escaped", "my team/order api", "/job/my%20team/job/order%20api", false},
		{"pre-encoded job path", "/job/prod/job/order-api", "/job/prod/job/order-api", false},
		{"empty rejected", "   ", "", true},
		{"dotdot rejected", "prod/../admin", "", true},
		{"encoded dotdot rejected", "prod/%2e%2e/admin", "", true},
		{"dot rejected", "./order", "", true},
		{"backslash rejected", `prod\order`, "", true},
		{"control char rejected", "prod/order\napi", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EncodeJobPath(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %q", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("EncodeJobPath(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestCrossOriginRedirectRejectedAndTokenNotLeaked(t *testing.T) {
	var evilHits atomic.Int32
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		evilHits.Add(1)
		t.Errorf("cross-origin server must never be hit (Auth=%q Cookie=%q Token=%q Crumb=%q)",
			r.Header.Get("Authorization"), r.Header.Get("Cookie"), r.Header.Get("Token"), r.Header.Get("Jenkins-Crumb"))
	}))
	defer evil.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL+"/steal", http.StatusFound)
	}))
	defer srv.Close()

	client, err := NewClient(EndpointConfig{
		BaseURL:       srv.URL,
		Username:      "ci-bot",
		APIToken:      "super-secret-api-token-123",
		SessionCookie: "JSESSIONID=secret-session-cookie-456",
		Timeout:       5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, apiErr := client.Connect(context.Background()); apiErr == nil {
		t.Fatal("expected cross-origin redirect to be rejected")
	}
	if evilHits.Load() != 0 {
		t.Fatalf("expected 0 hits to cross-origin server, got %d", evilHits.Load())
	}
}

func TestAuthErrorsRedactSecrets(t *testing.T) {
	const (
		apiToken        = "11ff22aa33bb44cc55dd66ee77"
		loginPassword   = "P@ssw0rd_Boundary_Secret_98765"
		configuredCook  = "ConfiguredCookieValue_99887766"
		runtimeSessCook = "RuntimeSessionCookie_ABCDEF123456"
		crumbVal        = "CrumbSecretValue_ZYXWVU987654"
	)

	// Straddle the 200-char truncation boundary.
	padding := strings.Repeat("x", 190)

	t.Run("api token and base64 basic auth redacted before truncate", func(t *testing.T) {
		basicB64 := base64.StdEncoding.EncodeToString([]byte("ci-bot:" + apiToken))
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(padding + apiToken + " hdr=" + basicB64))
		}))
		defer srv.Close()

		client, err := NewClient(EndpointConfig{
			BaseURL:  srv.URL,
			Username: "ci-bot",
			APIToken: apiToken,
			Timeout:  5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, apiErr := client.Connect(context.Background())
		if apiErr == nil {
			t.Fatal("expected auth error")
		}
		if strings.Contains(apiErr.Error(), apiToken[:8]) {
			t.Fatalf("api token prefix leaked across truncation boundary: %s", apiErr.Error())
		}
		if strings.Contains(apiErr.Error(), basicB64[:8]) {
			t.Fatalf("base64 basic auth leaked: %s", apiErr.Error())
		}
		if !strings.Contains(apiErr.Error(), "***") {
			t.Fatalf("expected *** marker in error: %s", apiErr.Error())
		}
	})

	t.Run("password and runtime Set-Cookie redacted before truncate", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: runtimeSessCook, Path: "/"})
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(padding + runtimeSessCook + " pw=" + loginPassword))
		}))
		defer srv.Close()

		client, err := NewClient(EndpointConfig{
			BaseURL:  srv.URL,
			Username: "ci-bot",
			Password: loginPassword,
			Timeout:  5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, apiErr := client.Connect(context.Background())
		if apiErr == nil {
			t.Fatal("expected upstream error")
		}
		if strings.Contains(apiErr.Error(), runtimeSessCook[:8]) {
			t.Fatalf("runtime Set-Cookie prefix leaked: %s", apiErr.Error())
		}
		if strings.Contains(apiErr.Error(), loginPassword[:8]) {
			t.Fatalf("password leaked: %s", apiErr.Error())
		}
	})

	t.Run("configured cookie and crumb redacted in AllSecrets", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/api/json":
				w.Header().Set("X-Jenkins", "2.479.1")
				_, _ = w.Write([]byte(`{"mode":"NORMAL","quietingDown":false}`))
			case "/crumbIssuer/api/json":
				_, _ = w.Write([]byte(`{"crumbRequestField":"Jenkins-Crumb","crumb":"` + crumbVal + `"}`))
			}
		}))
		defer srv.Close()

		client, err := NewClient(EndpointConfig{
			BaseURL:       srv.URL,
			SessionCookie: "JSESSIONID=" + configuredCook,
			Timeout:       5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, apiErr := client.Connect(context.Background()); apiErr != nil {
			t.Fatalf("unexpected connect error: %v", apiErr)
		}
		got := RedactAndTruncate(padding+crumbVal+" cookie="+configuredCook, 200, client.AllSecrets()...)
		if strings.Contains(got, crumbVal[:8]) || strings.Contains(got, configuredCook[:8]) {
			t.Fatalf("crumb or cookie leaked: %s", got)
		}
	})
}

func TestCrumbFetchAndRetryOn403(t *testing.T) {
	var crumbCalls atomic.Int32
	var postCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/json":
			w.Header().Set("X-Jenkins", "2.479.2")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"mode":"NORMAL","quietingDown":false}`))
		case "/crumbIssuer/api/json":
			n := crumbCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				_, _ = w.Write([]byte(`{"crumbRequestField":"Jenkins-Crumb","crumb":"crumb-old"}`))
			} else {
				_, _ = w.Write([]byte(`{"crumbRequestField":"Jenkins-Crumb","crumb":"crumb-new"}`))
			}
		case "/job/demo/build":
			call := postCalls.Add(1)
			gotCrumb := r.Header.Get("Jenkins-Crumb")
			if call == 1 {
				if gotCrumb != "crumb-old" {
					t.Errorf("expected crumb-old on first POST, got %q", gotCrumb)
				}
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`<html>Error 403 No valid crumb was included in the request</html>`))
				return
			}
			if gotCrumb != "crumb-new" {
				t.Errorf("expected crumb-new on retry POST, got %q", gotCrumb)
			}
			w.Header().Set("Location", "/queue/item/77/")
			w.WriteHeader(http.StatusCreated)
		}
	}))
	defer srv.Close()

	// Password mode fetches crumb and retries once on 403 crumb error.
	client, err := NewClient(EndpointConfig{
		BaseURL:  srv.URL,
		Username: "admin",
		Password: "secret",
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	status, apiErr := client.Connect(context.Background())
	if apiErr != nil {
		t.Fatalf("connect failed: %v", apiErr)
	}
	if !status.CrumbEnabled || status.JenkinsVersion != "2.479.2" {
		t.Fatalf("unexpected status: %+v", status)
	}

	qid, _, apiErr := client.PostBuild(context.Background(), "/job/demo/build", nil)
	if apiErr != nil {
		t.Fatalf("expected PostBuild retry to succeed, got: %v", apiErr)
	}
	if qid != 77 {
		t.Fatalf("expected queueID 77, got %d", qid)
	}
	if crumbCalls.Load() != 2 || postCalls.Load() != 2 {
		t.Fatalf("expected 2 crumb calls & 2 post calls, got crumb=%d post=%d", crumbCalls.Load(), postCalls.Load())
	}

	// API Token mode must skip /crumbIssuer/api/json entirely.
	crumbBefore := crumbCalls.Load()
	tokClient, err := NewClient(EndpointConfig{
		BaseURL:  srv.URL,
		Username: "ci-bot",
		APIToken: "tok-123",
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tokClient.Connect(context.Background()); err != nil {
		t.Fatalf("api token connect failed: %v", err)
	}
	if crumbCalls.Load() != crumbBefore {
		t.Fatalf("api_token mode must NOT call /crumbIssuer/api/json")
	}
}

func TestProgressiveLogAndQueueToBuildFlow(t *testing.T) {
	const secretTok = "SecretInsideConsoleLog_9988"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/job/prod/job/order-api/buildWithParameters":
			w.Header().Set("Location", "http://"+r.Host+"/queue/item/123/")
			w.WriteHeader(http.StatusCreated)
		case "/job/prod/job/order-api/15/logText/progressiveText":
			start := r.URL.Query().Get("start")
			if start == "0" {
				w.Header().Set("X-Text-Size", "12")
				w.Header().Set("X-More-Data", "true")
				_, _ = w.Write([]byte("line1\nline2\n"))
			} else {
				w.Header().Set("X-Text-Size", "55")
				w.Header().Set("X-More-Data", "false")
				_, _ = w.Write([]byte("done token=" + secretTok + "\n"))
			}
		}
	}))
	defer srv.Close()

	client, err := NewClient(EndpointConfig{
		BaseURL:  srv.URL,
		Username: "ci-bot",
		APIToken: secretTok,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	qid, qurl, apiErr := client.PostBuild(context.Background(), "/job/prod/job/order-api/buildWithParameters", nil)
	if apiErr != nil {
		t.Fatalf("PostBuild failed: %v", apiErr)
	}
	if qid != 123 || !strings.Contains(qurl, "/queue/item/123/") {
		t.Fatalf("unexpected queue response: id=%d url=%q", qid, qurl)
	}

	c1, apiErr := client.GetProgressiveText(context.Background(), "/job/prod/job/order-api/15/logText/progressiveText", 0, 0)
	if apiErr != nil {
		t.Fatalf("chunk1 failed: %v", apiErr)
	}
	if !c1.HasMore || c1.NextStart != 12 || c1.Text != "line1\nline2\n" {
		t.Fatalf("unexpected chunk1: %+v", c1)
	}

	c2, apiErr := client.GetProgressiveText(context.Background(), "/job/prod/job/order-api/15/logText/progressiveText", c1.NextStart, 0)
	if apiErr != nil {
		t.Fatalf("chunk2 failed: %v", apiErr)
	}
	if c2.HasMore || strings.Contains(c2.Text, secretTok) || !strings.Contains(c2.Text, "***") {
		t.Fatalf("unexpected or unredacted chunk2: %+v", c2)
	}
}
