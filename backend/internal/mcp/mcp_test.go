package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/service"
)

func TestManifestMCPParityAndSchema(t *testing.T) {
	manifestPath := filepath.Join("..", "..", "..", "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest.json: %v", err)
	}

	var manifest struct {
		Contributions []struct {
			Type          string `json:"type"`
			ExternalTools bool   `json:"external_tools"`
			AITools       bool   `json:"ai_tools"`
			Toolsets      []struct {
				ID string `json:"id"`
			} `json:"toolsets"`
			Tools map[string]struct {
				Toolset string `json:"toolset"`
				Access  string `json:"access"`
			} `json:"tools"`
		} `json:"contributions"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse manifest.json: %v", err)
	}

	var mcpToolsManifest map[string]struct {
		Toolset string `json:"toolset"`
		Access  string `json:"access"`
	}
	foundMCP := false
	for _, c := range manifest.Contributions {
		if c.Type == "mcp" {
			foundMCP = true
			if !c.ExternalTools || !c.AITools {
				t.Fatalf("expected external_tools and ai_tools to be true")
			}
			if len(c.Toolsets) != 6 {
				t.Fatalf("expected 6 toolsets, got %d", len(c.Toolsets))
			}
			mcpToolsManifest = c.Tools
		}
	}
	if !foundMCP {
		t.Fatalf("manifest.json missing mcp contribution")
	}

	tools := Tools()
	if len(tools) != 24 {
		t.Fatalf("expected 24 MCP tools, got %d", len(tools))
	}
	if len(mcpToolsManifest) != len(tools) {
		t.Fatalf("manifest tools count (%d) != Go Tools() count (%d)", len(mcpToolsManifest), len(tools))
	}

	validProp := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	seen := map[string]bool{}
	for _, tool := range tools {
		if seen[tool.Name] {
			t.Fatalf("duplicate tool name: %s", tool.Name)
		}
		seen[tool.Name] = true

		decl, ok := mcpToolsManifest[tool.Name]
		if !ok {
			t.Fatalf("tool %s missing from manifest.json", tool.Name)
		}

		readOnly, _ := tool.Annotations["readOnlyHint"].(bool)
		destructive, _ := tool.Annotations["destructiveHint"].(bool)
		switch decl.Access {
		case "read":
			if !readOnly {
				t.Errorf("read tool %s must set readOnlyHint: true", tool.Name)
			}
			if destructive {
				t.Errorf("read tool %s must not set destructiveHint", tool.Name)
			}
		case "write":
			if readOnly {
				t.Errorf("write tool %s must not set readOnlyHint: true", tool.Name)
			}
		case "full":
			if readOnly {
				t.Errorf("full tool %s must not set readOnlyHint: true", tool.Name)
			}
			if !destructive {
				t.Errorf("full tool %s must set destructiveHint: true", tool.Name)
			}
		default:
			t.Errorf("invalid access level %q on %s", decl.Access, tool.Name)
		}

		props, _ := tool.InputSchema["properties"].(map[string]any)
		for key := range props {
			if !validProp.MatchString(key) {
				t.Errorf("tool %s has non-portable property key %q", tool.Name, key)
			}
			lower := strings.ToLower(key)
			if lower == "connectionid" || lower == "password" || lower == "api_token" || lower == "session_cookie" {
				t.Errorf("tool %s must not declare credential/connection field %q", tool.Name, key)
			}
		}
	}
}

func TestReleaseOrchestrationPrimitivesViaMCP(t *testing.T) {
	var queuePoll atomic.Int32
	var buildPoll atomic.Int32
	var stopped atomic.Bool
	var deleted atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/json":
			w.Header().Set("X-Jenkins", "2.479.1")
			_, _ = w.Write([]byte(`{"mode":"NORMAL","quietingDown":false,"numExecutors":4}`))
		case "/computer/api/json":
			_, _ = w.Write([]byte(`{"computer":[{"displayName":"linux-agent-1","offline":false,"temporarilyOffline":false,"idle":true,"numExecutors":4,"assignedLabels":[{"name":"linux"},{"name":"release"}],"executors":[{"number":0,"idle":true},{"number":1,"idle":true}]}]}`))
		case "/job/prod/job/order-api/api/json":
			_, _ = w.Write([]byte(`{"name":"order-api","fullName":"prod/order-api","_class":"org.jenkinsci.plugins.workflow.job.WorkflowJob","color":"blue","buildable":true,"disabled":false,"property":[{"_class":"hudson.model.ParametersDefinitionProperty","parameterDefinitions":[{"name":"TAG","type":"StringParameterDefinition","defaultParameterValue":{"value":"v1.0.0"}}]}],"builds":[{"number":10,"result":"SUCCESS","building":false}]}`))
		case "/job/prod/job/order-api/buildWithParameters":
			w.Header().Set("Location", "http://"+r.Host+"/queue/item/501/")
			w.WriteHeader(http.StatusCreated)
		case "/queue/item/501/api/json":
			n := queuePoll.Add(1)
			if n == 1 {
				_, _ = w.Write([]byte(`{"id":501,"why":"Waiting for executor"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":501,"executable":{"number":11}}`))
		case "/job/prod/job/order-api/11/api/json":
			n := buildPoll.Add(1)
			if n == 1 {
				_, _ = w.Write([]byte(`{"number":11,"displayName":"#11","building":true,"result":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"number":11,"displayName":"#11","building":false,"result":"SUCCESS","duration":4200,"artifacts":[{"fileName":"app.jar","relativePath":"target/app.jar"}]}`))
		case "/job/prod/job/order-api/11/wfapi/describe":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","durationMillis":4200,"stages":[{"id":"1","name":"Build","status":"SUCCESS","durationMillis":2000},{"id":"2","name":"Deploy","status":"SUCCESS","durationMillis":2200}]}`))
		case "/job/prod/job/order-api/11/logText/progressiveText":
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("X-Text-Size", "24")
			w.Header().Set("X-More-Data", "false")
			_, _ = w.Write([]byte("Build started\nFinished: SUCCESS\n"))
		case "/job/prod/job/order-api/11/stop":
			stopped.Store(true)
			w.WriteHeader(http.StatusOK)
		case "/job/prod/job/order-api/11/doDelete":
			deleted.Store(true)
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := jenkins.NewClient(jenkins.EndpointConfig{
		BaseURL:  srv.URL,
		Username: "ci-bot",
		APIToken: "tok-release",
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(client)
	ctx := context.Background()

	// 1. check_node_health
	hRes := Call(ctx, svc, "check_node_health", map[string]any{
		"label":            "release",
		"minOnlineNodes":   1,
		"minFreeExecutors": 2,
	})
	if isErr, _ := hRes["isError"].(bool); isErr {
		t.Fatalf("check_node_health error: %+v", hRes)
	}
	hText := hRes["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(hText, `"healthy": true`) {
		t.Fatalf("unexpected health output: %s", hText)
	}

	// 2. get_release_readiness
	rRes := Call(ctx, svc, "get_release_readiness", map[string]any{
		"jobs":             []any{"prod/order-api"},
		"requiredLabel":    "release",
		"minOnlineNodes":   1,
		"minFreeExecutors": 2,
	})
	if isErr, _ := rRes["isError"].(bool); isErr {
		t.Fatalf("get_release_readiness error: %+v", rRes)
	}
	rText := rRes["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(rText, `"ready": true`) {
		t.Fatalf("unexpected readiness output: %s", rText)
	}

	// 3. trigger_build_and_wait
	wRes := Call(ctx, svc, "trigger_build_and_wait", map[string]any{
		"fullName":       "prod/order-api",
		"parameters":     []any{map[string]any{"name": "TAG", "value": "v2.0.0"}},
		"timeoutSecs":    10,
		"pollIntervalMs": 200,
		"tailLines":      20,
	})
	if isErr, _ := wRes["isError"].(bool); isErr {
		t.Fatalf("trigger_build_and_wait error: %+v", wRes)
	}
	wText := wRes["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(wText, `"result": "SUCCESS"`) || !strings.Contains(wText, `"buildNumber": 11`) || !strings.Contains(wText, "Finished: SUCCESS") || !strings.Contains(wText, "Deploy") {
		t.Fatalf("unexpected trigger_build_and_wait output: %s", wText)
	}

	// 4. batch_trigger_builds (fire-and-forget)
	bRes := Call(ctx, svc, "batch_trigger_builds", map[string]any{
		"items":             []any{map[string]any{"fullName": "prod/order-api", "parameters": []any{map[string]any{"name": "TAG", "value": "v2.0.1"}}}},
		"waitForCompletion": false,
	})
	if isErr, _ := bRes["isError"].(bool); isErr {
		t.Fatalf("batch_trigger_builds error: %+v", bRes)
	}
	bText := bRes["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(bText, `"triggered": 1`) || !strings.Contains(bText, `"queueId": 501`) {
		t.Fatalf("unexpected batch_trigger_builds output: %s", bText)
	}

	// 5. stop_build & delete_build
	sRes := Call(ctx, svc, "stop_build", map[string]any{"fullName": "prod/order-api", "number": 11, "mode": "stop"})
	if isErr, _ := sRes["isError"].(bool); isErr || !stopped.Load() {
		t.Fatalf("stop_build failed: res=%+v stopped=%v", sRes, stopped.Load())
	}
	dRes := Call(ctx, svc, "delete_build", map[string]any{"fullName": "prod/order-api", "number": 11})
	if isErr, _ := dRes["isError"].(bool); isErr || !deleted.Load() {
		t.Fatalf("delete_build failed: res=%+v deleted=%v", dRes, deleted.Load())
	}
}
