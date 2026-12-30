package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/service"
)

const sessionCacheTTL = 10 * time.Minute

type cachedSession struct {
	svc         *service.Service
	fingerprint string
	lastUsed    time.Time
}

// Pool caches authenticated Jenkins sessions for stateless mcp/call requests
// keyed by connection ID and verified by config fingerprint.
type Pool struct {
	mu       sync.Mutex
	sessions map[string]*cachedSession
}

func NewPool() *Pool {
	return &Pool{sessions: map[string]*cachedSession{}}
}

func (p *Pool) GetOrCreate(ctx context.Context, connID string, cfg jenkins.EndpointConfig) (*service.Service, *jenkins.APIError) {
	fp := cfg.Fingerprint()
	key := strings.TrimSpace(connID)
	if key == "" {
		key = fp
	}
	now := time.Now()

	p.mu.Lock()
	for k, entry := range p.sessions {
		if now.Sub(entry.lastUsed) > sessionCacheTTL {
			delete(p.sessions, k)
		}
	}
	if entry, ok := p.sessions[key]; ok && entry.fingerprint == fp {
		entry.lastUsed = now
		svc := entry.svc
		p.mu.Unlock()
		return svc, nil
	}
	p.mu.Unlock()

	client, err := jenkins.NewClient(cfg)
	if err != nil {
		return nil, jenkins.NewErrorWithDetail(jenkins.ErrUpstream, "初始化 Jenkins 客户端失败", jenkins.RedactAndTruncate(err.Error(), 200, cfg.Secrets()...))
	}
	svc := service.New(client)
	if _, connErr := svc.Connect(ctx); connErr != nil {
		return nil, connErr
	}

	p.mu.Lock()
	p.sessions[key] = &cachedSession{svc: svc, fingerprint: fp, lastUsed: now}
	p.mu.Unlock()
	return svc, nil
}

// Call executes one MCP tool against the resolved service and returns a standard
// MCP CallToolResult payload with all secrets redacted from errors.
func Call(ctx context.Context, svc *service.Service, tool string, args map[string]any) map[string]any {
	res, err := dispatchTool(ctx, svc, strings.TrimSpace(tool), args)
	if err != nil {
		secrets := svc.Client().AllSecrets()
		secrets = append(secrets, collectParamValuesForRedaction(args)...)
		safeMsg := jenkins.Redact(err.Error(), secrets...)
		return TextResult(safeMsg, true)
	}
	encoded, marshalErr := json.MarshalIndent(res, "", "  ")
	if marshalErr != nil {
		return TextResult("序列化工具结果失败", true)
	}
	return TextResult(string(encoded), false)
}

func TextResult(text string, isError bool) map[string]any {
	return map[string]any{
		"content": []any{map[string]any{"type": "text", "text": text}},
		"isError": isError,
	}
}

func dispatchTool(ctx context.Context, svc *service.Service, tool string, args map[string]any) (any, *jenkins.APIError) {
	switch tool {
	// dashboard
	case "get_jenkins_overview":
		return svc.Overview(ctx)
	case "list_views":
		items, err := svc.ListViews(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items, "total": len(items)}, nil

	// jobs
	case "list_jobs":
		return svc.ListJobs(ctx, service.JobFilter{
			View:       argStr(args, "view"),
			FolderPath: argStr(args, "folderPath"),
			Keyword:    argStr(args, "keyword"),
			Status:     argStr(args, "status"),
			Kind:       argStr(args, "kind"),
			Recursive:  argBool(args, "recursive"),
			MaxDepth:   argInt(args, "maxDepth"),
		})
	case "get_job":
		return svc.GetJob(ctx, argStr(args, "fullName"))
	case "get_job_parameters":
		items, err := svc.GetJobParameters(ctx, argStr(args, "fullName"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"fullName": argStr(args, "fullName"), "parameters": items}, nil
	case "trigger_build":
		return svc.TriggerBuild(ctx, argStr(args, "fullName"), parseBuildParams(args["parameters"]))
	case "enable_job":
		return svc.EnableJob(ctx, argStr(args, "fullName"))
	case "disable_job":
		return svc.DisableJob(ctx, argStr(args, "fullName"))
	case "delete_job":
		return svc.DeleteJob(ctx, argStr(args, "fullName"))

	// builds
	case "list_builds":
		items, err := svc.ListBuilds(ctx, argStr(args, "fullName"), argInt(args, "limit"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"fullName": argStr(args, "fullName"), "items": items, "total": len(items)}, nil
	case "get_build":
		return svc.GetBuild(ctx, argStr(args, "fullName"), argInt(args, "number"))
	case "get_build_stages":
		return svc.GetBuildStages(ctx, argStr(args, "fullName"), argInt(args, "number"))
	case "get_build_log":
		return svc.GetBuildLog(ctx, argStr(args, "fullName"), argInt(args, "number"), argInt64(args, "start"), argInt(args, "maxBytes"))
	case "get_build_artifacts":
		items, err := svc.GetBuildArtifacts(ctx, argStr(args, "fullName"), argInt(args, "number"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"fullName": argStr(args, "fullName"), "number": argInt(args, "number"), "artifacts": items}, nil
	case "stop_build":
		return svc.StopBuild(ctx, argStr(args, "fullName"), argInt(args, "number"), argStr(args, "mode"))
	case "delete_build":
		return svc.DeleteBuild(ctx, argStr(args, "fullName"), argInt(args, "number"))

	// queue
	case "list_queue":
		items, err := svc.ListQueue(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items, "total": len(items)}, nil
	case "cancel_queue_item":
		return svc.CancelQueueItem(ctx, argInt64(args, "id"))

	// nodes
	case "list_nodes":
		items, err := svc.ListNodes(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items, "total": len(items)}, nil
	case "check_node_health":
		return svc.CheckNodeHealth(ctx, argStr(args, "label"), argStrSlice(args, "nodeNames"), argInt(args, "minOnlineNodes"), argInt(args, "minFreeExecutors"))
	case "toggle_node_offline":
		return svc.ToggleNodeOffline(ctx, argStr(args, "nodeName"), argBool(args, "offline"), argStr(args, "offlineMessage"))

	// release
	case "get_release_readiness":
		return svc.GetReleaseReadiness(ctx, argStrSlice(args, "jobs"), argStr(args, "requiredLabel"), argInt(args, "minOnlineNodes"), argInt(args, "minFreeExecutors"))
	case "trigger_build_and_wait":
		return svc.TriggerBuildAndWait(ctx, service.TriggerAndWaitInput{
			FullName:       argStr(args, "fullName"),
			Parameters:     parseBuildParams(args["parameters"]),
			TimeoutSecs:    argInt(args, "timeoutSecs"),
			PollIntervalMs: argInt(args, "pollIntervalMs"),
			TailLines:      argInt(args, "tailLines"),
		})
	case "batch_trigger_builds":
		return svc.BatchTriggerBuilds(ctx, service.BatchTriggerInput{
			Items:             parseBatchItems(args["items"]),
			Parallel:          argBool(args, "parallel"),
			WaitForCompletion: argBool(args, "waitForCompletion"),
			FailFast:          argBool(args, "failFast"),
			TimeoutSecs:       argInt(args, "timeoutSecs"),
			PollIntervalMs:    argInt(args, "pollIntervalMs"),
			TailLines:         argInt(args, "tailLines"),
		})

	default:
		return nil, jenkins.NewError(jenkins.ErrMethodNotFound, fmt.Sprintf("Unknown MCP tool: %s", tool))
	}
}

func parseBuildParams(raw any) map[string]string {
	if raw == nil {
		return nil
	}
	out := map[string]string{}
	switch v := raw.(type) {
	case map[string]any:
		for k, val := range v {
			name := strings.TrimSpace(k)
			if name == "" || val == nil {
				continue
			}
			out[name] = fmt.Sprintf("%v", val)
		}
	case map[string]string:
		for k, val := range v {
			name := strings.TrimSpace(k)
			if name != "" {
				out[name] = val
			}
		}
	case []any:
		for _, item := range v {
			rec, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name := argStr(rec, "name")
			if name == "" {
				continue
			}
			if val, exists := rec["value"]; exists && val != nil {
				out[name] = fmt.Sprintf("%v", val)
			} else {
				out[name] = ""
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func parseBatchItems(raw any) []service.BatchBuildItem {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]service.BatchBuildItem, 0, len(arr))
	for _, it := range arr {
		rec, ok := it.(map[string]any)
		if !ok {
			continue
		}
		fn := argStr(rec, "fullName")
		if fn == "" {
			continue
		}
		out = append(out, service.BatchBuildItem{
			FullName:   fn,
			Parameters: parseBuildParams(rec["parameters"]),
		})
	}
	return out
}

func collectParamValuesForRedaction(args map[string]any) []string {
	if args == nil {
		return nil
	}
	var out []string
	checkMap := func(m map[string]string) {
		for k, v := range m {
			lk := strings.ToLower(k)
			if len(v) >= 3 && (strings.Contains(lk, "pass") || strings.Contains(lk, "token") || strings.Contains(lk, "secret") || strings.Contains(lk, "key")) {
				out = append(out, v)
			}
		}
	}
	checkMap(parseBuildParams(args["parameters"]))
	for _, it := range parseBatchItems(args["items"]) {
		checkMap(it.Parameters)
	}
	return out
}

func argStr(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	switch v := m[k].(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case float64:
		return fmt.Sprintf("%v", v)
	default:
		return ""
	}
}

func argInt(m map[string]any, k string) int {
	return int(argInt64(m, k))
}

func argInt64(m map[string]any, k string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[k].(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	case string:
		var n int64
		_, _ = fmt.Sscanf(strings.TrimSpace(v), "%d", &n)
		return n
	default:
		return 0
	}
}

func argBool(m map[string]any, k string) bool {
	if m == nil {
		return false
	}
	switch v := m[k].(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true") || v == "1"
	case float64:
		return v != 0
	default:
		return false
	}
}

func argStrSlice(m map[string]any, k string) []string {
	if m == nil {
		return nil
	}
	raw, ok := m[k]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, it := range v {
			if s, ok := it.(string); ok {
				if trimmed := strings.TrimSpace(s); trimmed != "" {
					out = append(out, trimmed)
				}
			}
		}
		return out
	default:
		return nil
	}
}
