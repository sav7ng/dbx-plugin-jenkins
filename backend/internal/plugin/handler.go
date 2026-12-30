package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	dbxpluginsdk "github.com/sav7ng/dbx-plugin-jenkins/backend/internal/dbxsdk"
	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/mcp"
	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/service"
)

const (
	PluginID           = "io.github.sav7ng.jenkins"
	apiCallTimeout     = 90 * time.Second
	waitCallMaxTimeout = 615 * time.Second
)

type Handler struct {
	mu       sync.RWMutex
	sessions map[string]*service.Service
	mcpPool  *mcp.Pool
}

func NewHandler() *Handler {
	return &Handler{
		sessions: map[string]*service.Service{},
		mcpPool:  mcp.NewPool(),
	}
}

func (h *Handler) Handle(
	_ dbxpluginsdk.RequestContext,
	method string,
	raw json.RawMessage,
	emitter *dbxpluginsdk.Emitter,
) (any, *dbxpluginsdk.PluginError) {
	params := map[string]any{}
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &params); err != nil {
			return nil, dbxpluginsdk.NewError(jenkins.ErrInvalidParams, "无法解析请求参数")
		}
	}
	notify := func(name string, payload any) {
		if emitter != nil {
			_ = emitter.Event(name, payload)
		}
	}
	result, apiErr := h.Dispatch(method, params, notify)
	if apiErr != nil {
		return nil, dbxpluginsdk.NewError(apiErr.Code, apiErr.Error())
	}
	return result, nil
}

func (h *Handler) Dispatch(method string, params map[string]any, notify func(string, any)) (any, *jenkins.APIError) {
	switch method {
	case "connection/test":
		return h.testConnection(params)
	case "connection/connect":
		return h.connect(params, notify)
	case "connection/disconnect":
		return h.disconnect(params, notify)
	case "connection/action":
		return h.action(params)
	case "mcp/tools":
		return mcp.ListResponse(), nil
	case "mcp/call":
		return h.callMCPTool(params)
	}

	svc, err := h.session(strVal(params["connectionId"], ""))
	if err != nil {
		return nil, err
	}
	timeout := apiCallTimeout
	if method == "jenkins/release/triggerAndWait" || method == "jenkins/release/batchTrigger" {
		timeout = waitCallMaxTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	switch method {
	case "jenkins/status":
		return svc.Status(), nil
	case "jenkins/reconnect":
		return svc.Reconnect(ctx)

	// Dashboard & views
	case "jenkins/dashboard/overview":
		return svc.Overview(ctx)
	case "jenkins/views/list":
		items, e := svc.ListViews(ctx)
		if e != nil {
			return nil, e
		}
		return map[string]any{"items": items}, nil

	// Jobs
	case "jenkins/jobs/list":
		var f service.JobFilter
		if e := decodeMap(params, &f); e != nil {
			return nil, e
		}
		return svc.ListJobs(ctx, f)
	case "jenkins/jobs/get":
		return svc.GetJob(ctx, strVal(params["fullName"], ""))
	case "jenkins/jobs/stageView":
		return svc.GetJobStageView(ctx, strVal(params["fullName"], ""), intVal(params["limit"]))
	case "jenkins/jobs/parameters":
		items, e := svc.GetJobParameters(ctx, strVal(params["fullName"], ""))
		if e != nil {
			return nil, e
		}
		return map[string]any{"items": items}, nil
	case "jenkins/jobs/trigger":
		return svc.TriggerBuild(ctx, strVal(params["fullName"], ""), strMapVal(params["parameters"]))
	case "jenkins/jobs/enable":
		return svc.EnableJob(ctx, strVal(params["fullName"], ""))
	case "jenkins/jobs/disable":
		return svc.DisableJob(ctx, strVal(params["fullName"], ""))

	// Builds
	case "jenkins/builds/list":
		items, e := svc.ListBuilds(ctx, strVal(params["fullName"], ""), intVal(params["limit"]))
		if e != nil {
			return nil, e
		}
		return map[string]any{"items": items}, nil
	case "jenkins/builds/get":
		return svc.GetBuild(ctx, strVal(params["fullName"], ""), intVal(params["number"]))
	case "jenkins/builds/stages":
		return svc.GetBuildStages(ctx, strVal(params["fullName"], ""), intVal(params["number"]))
	case "jenkins/builds/stageLog":
		return svc.GetStageLog(ctx, strVal(params["fullName"], ""), intVal(params["number"]), strVal(params["stageId"], ""))
	case "jenkins/builds/log":
		return svc.GetBuildLog(ctx, strVal(params["fullName"], ""), intVal(params["number"]), int64Val(params["start"]), intVal(params["maxBytes"]))
	case "jenkins/builds/artifacts":
		items, e := svc.GetBuildArtifacts(ctx, strVal(params["fullName"], ""), intVal(params["number"]))
		if e != nil {
			return nil, e
		}
		return map[string]any{"items": items}, nil
	case "jenkins/builds/stop":
		return svc.StopBuild(ctx, strVal(params["fullName"], ""), intVal(params["number"]), strVal(params["mode"], "stop"))
	case "jenkins/builds/delete":
		return svc.DeleteBuild(ctx, strVal(params["fullName"], ""), intVal(params["number"]))

	// Queue
	case "jenkins/queue/list":
		items, e := svc.ListQueue(ctx)
		if e != nil {
			return nil, e
		}
		return map[string]any{"items": items}, nil
	case "jenkins/queue/cancel":
		return svc.CancelQueueItem(ctx, int64Val(params["id"]))

	// Nodes
	case "jenkins/nodes/list":
		items, e := svc.ListNodes(ctx)
		if e != nil {
			return nil, e
		}
		return map[string]any{"items": items}, nil
	case "jenkins/nodes/health":
		return svc.CheckNodeHealth(ctx, strVal(params["label"], ""), strSliceVal(params["nodeNames"]), intVal(params["minOnlineNodes"]), intVal(params["minFreeExecutors"]))
	case "jenkins/nodes/toggleOffline":
		return svc.ToggleNodeOffline(ctx, strVal(params["nodeName"], ""), boolVal(params["offline"]), strVal(params["offlineMessage"], ""))

	// Release orchestration primitives
	case "jenkins/release/readiness":
		return svc.GetReleaseReadiness(ctx, strSliceVal(params["jobs"]), strVal(params["requiredLabel"], ""), intVal(params["minOnlineNodes"]), intVal(params["minFreeExecutors"]))
	case "jenkins/release/triggerAndWait":
		var in service.TriggerAndWaitInput
		if e := decodeMap(params, &in); e != nil {
			return nil, e
		}
		return svc.TriggerBuildAndWait(ctx, in)
	case "jenkins/release/batchTrigger":
		var in service.BatchTriggerInput
		if e := decodeMap(params, &in); e != nil {
			return nil, e
		}
		return svc.BatchTriggerBuilds(ctx, in)

	default:
		return nil, jenkins.NewError(jenkins.ErrMethodNotFound, "插件不支持该方法："+method)
	}
}

// --- Connection Lifecycle ---

type lifecycleParams struct {
	Provider struct {
		ID           string `json:"id"`
		DatabaseType string `json:"databaseType"`
	} `json:"provider"`
	Connection struct {
		ID                string         `json:"id"`
		Name              string         `json:"name"`
		Host              string         `json:"host"`
		Port              int            `json:"port"`
		Username          string         `json:"username"`
		Password          string         `json:"password"`
		ExternalConfig    map[string]any `json:"external_config"`
		ConnectionSecrets map[string]any `json:"connection_secrets"`
	} `json:"connection"`
	Runtime struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"runtime"`
	Action struct {
		ID string `json:"id"`
	} `json:"action"`
}

func resolveEndpoint(lc lifecycleParams) (jenkins.EndpointConfig, *jenkins.APIError) {
	host := strings.TrimSpace(lc.Runtime.Host)
	if host == "" {
		host = strings.TrimSpace(lc.Connection.Host)
	}
	port := lc.Runtime.Port
	if port <= 0 {
		port = lc.Connection.Port
	}
	cfg := lc.Connection.ExternalConfig
	scheme := strings.ToLower(strings.TrimSpace(strVal(cfg["scheme"], "https")))
	contextPath := strVal(cfg["context_path"], "/")

	baseURL, err := jenkins.BuildBaseURL(scheme, host, port, contextPath)
	if err != nil {
		return jenkins.EndpointConfig{}, err
	}

	username := strings.TrimSpace(lc.Connection.Username)
	password := lc.Connection.Password
	secrets := lc.Connection.ConnectionSecrets
	apiToken := ""
	sessionCookie := ""
	if secrets != nil {
		apiToken = strings.TrimSpace(strVal(secrets["api_token"], ""))
		if password == "" {
			password = strVal(secrets["password"], "")
		}
		sessionCookie = strings.TrimSpace(strVal(secrets["session_cookie"], ""))
	}

	return jenkins.EndpointConfig{
		BaseURL:       baseURL,
		Username:      username,
		APIToken:      apiToken,
		Password:      password,
		SessionCookie: sessionCookie,
		Timeout:       jenkins.ClampTimeout(intVal(cfg["connect_timeout_secs"])),
		InsecureTLS:   boolVal(cfg["skip_tls_verify"]),
	}, nil
}

func (h *Handler) testConnection(params map[string]any) (any, *jenkins.APIError) {
	var lc lifecycleParams
	if err := decodeMap(params, &lc); err != nil {
		return map[string]any{"success": false, "message": err.Error()}, nil
	}
	cfg, err := resolveEndpoint(lc)
	if err != nil {
		return map[string]any{"success": false, "message": err.Error()}, nil
	}
	client, clientErr := jenkins.NewClient(cfg)
	if clientErr != nil {
		return map[string]any{"success": false, "message": "初始化 HTTP 客户端失败"}, nil
	}
	svc := service.New(client)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	status, connErr := svc.Connect(ctx)
	if connErr != nil {
		return map[string]any{"success": false, "message": jenkins.Redact(connErr.Error(), svc.Client().AllSecrets()...)}, nil
	}
	ver := status.JenkinsVersion
	if ver == "" {
		ver = "Jenkins"
	} else {
		ver = "Jenkins " + ver
	}
	return map[string]any{
		"success": true,
		"message": fmt.Sprintf("连接成功：%s（%s，认证模式：%s）", cfg.BaseURL, ver, status.AuthMode),
	}, nil
}

func (h *Handler) connect(params map[string]any, notify func(string, any)) (any, *jenkins.APIError) {
	var lc lifecycleParams
	if err := decodeMap(params, &lc); err != nil {
		return nil, err
	}
	connID := strings.TrimSpace(lc.Connection.ID)
	if connID == "" {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "缺少连接 ID")
	}
	cfg, err := resolveEndpoint(lc)
	if err != nil {
		return nil, err
	}
	client, clientErr := jenkins.NewClient(cfg)
	if clientErr != nil {
		return nil, jenkins.NewError(jenkins.ErrUpstream, "初始化 HTTP 客户端失败")
	}
	svc := service.New(client)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	status, connErr := svc.Connect(ctx)
	if connErr != nil {
		return nil, jenkins.NewError(connErr.Code, jenkins.Redact(connErr.Error(), svc.Client().AllSecrets()...))
	}

	h.mu.Lock()
	h.sessions[connID] = svc
	h.mu.Unlock()

	if notify != nil {
		notify("jenkins/connectionChanged", map[string]any{
			"connectionId": connID,
			"state":        "connected",
			"status":       status,
		})
	}
	return map[string]any{
		"success": true,
		"message": fmt.Sprintf("已连接 %s", cfg.BaseURL),
		"status":  status,
	}, nil
}

func (h *Handler) disconnect(params map[string]any, notify func(string, any)) (any, *jenkins.APIError) {
	connID := strVal(params["connectionId"], "")
	if connID == "" {
		if connMap, ok := params["connection"].(map[string]any); ok {
			connID = strVal(connMap["id"], "")
		}
	}
	h.mu.Lock()
	delete(h.sessions, connID)
	h.mu.Unlock()
	if notify != nil {
		notify("jenkins/connectionChanged", map[string]any{
			"connectionId": connID,
			"state":        "disconnected",
		})
	}
	return map[string]any{"success": true}, nil
}

func (h *Handler) action(params map[string]any) (any, *jenkins.APIError) {
	var lc lifecycleParams
	if err := decodeMap(params, &lc); err != nil {
		return nil, err
	}
	switch lc.Action.ID {
	case "detect-endpoint":
		return detectEndpoint(lc)
	default:
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "未知连接动作："+lc.Action.ID)
	}
}

func (h *Handler) callMCPTool(params map[string]any) (any, *jenkins.APIError) {
	lcMap, ok := params["lifecycle"].(map[string]any)
	if !ok {
		return mcp.TextResult("Missing connection lifecycle payload", true), nil
	}
	var lc lifecycleParams
	if err := decodeMap(lcMap, &lc); err != nil {
		return mcp.TextResult("Invalid lifecycle payload: "+err.Error(), true), nil
	}
	cfg, err := resolveEndpoint(lc)
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	toolName := strVal(params["tool"], "")
	timeout := apiCallTimeout
	if toolName == "trigger_build_and_wait" || toolName == "batch_trigger_builds" {
		timeout = waitCallMaxTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	svc, connErr := h.mcpPool.GetOrCreate(ctx, lc.Connection.ID, cfg)
	if connErr != nil {
		return mcp.TextResult(jenkins.Redact(connErr.Error(), cfg.Secrets()...), true), nil
	}
	args, _ := params["arguments"].(map[string]any)
	return mcp.Call(ctx, svc, toolName, args), nil
}

func (h *Handler) session(connID string) (*service.Service, *jenkins.APIError) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if connID != "" {
		if svc, ok := h.sessions[connID]; ok {
			return svc, nil
		}
	}
	return nil, jenkins.NewError(jenkins.ErrNoSession, "Jenkins 连接会话已失效，请在侧边栏重新打开该连接")
}

func decodeMap(m map[string]any, target any) *jenkins.APIError {
	encoded, err := json.Marshal(m)
	if err != nil {
		return jenkins.NewError(jenkins.ErrInvalidParams, "无法解析参数")
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		return jenkins.NewErrorWithDetail(jenkins.ErrInvalidParams, "参数格式错误", err.Error())
	}
	return nil
}

func strVal(v any, fallback string) string {
	switch x := v.(type) {
	case string:
		if strings.TrimSpace(x) != "" {
			return strings.TrimSpace(x)
		}
	case float64:
		return strconv.Itoa(int(x))
	}
	return fallback
}

func intVal(v any) int {
	return int(int64Val(v))
}

func int64Val(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	default:
		return 0
	}
}

func boolVal(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return strings.EqualFold(x, "true") || x == "1"
	case float64:
		return x != 0
	default:
		return false
	}
}

func strSliceVal(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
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

func strMapVal(v any) map[string]string {
	if v == nil {
		return nil
	}
	out := map[string]string{}
	switch x := v.(type) {
	case map[string]string:
		return x
	case map[string]any:
		for k, val := range x {
			name := strings.TrimSpace(k)
			if name == "" || val == nil {
				continue
			}
			out[name] = fmt.Sprintf("%v", val)
		}
	}
	return out
}
