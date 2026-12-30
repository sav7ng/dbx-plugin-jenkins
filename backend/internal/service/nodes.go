package service

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

const computerTree = "computer[displayName,description,offline,temporarilyOffline,offlineCauseReason,idle,numExecutors,assignedLabels[name],executors[number,idle,progress,currentExecutable[_class,number,fullDisplayName,url]],oneOffExecutors[number,idle,progress,currentExecutable[_class,number,fullDisplayName,url]],monitorData[*]]"

type rawExecutor struct {
	Number            int  `json:"number"`
	Idle              bool `json:"idle"`
	Progress          int  `json:"progress"`
	CurrentExecutable *struct {
		Class           string `json:"_class"`
		Number          int    `json:"number"`
		FullDisplayName string `json:"fullDisplayName"`
		URL             string `json:"url"`
	} `json:"currentExecutable"`
}

type rawComputer struct {
	DisplayName        string `json:"displayName"`
	Description        string `json:"description"`
	Offline            bool   `json:"offline"`
	TemporarilyOffline bool   `json:"temporarilyOffline"`
	OfflineCauseReason string `json:"offlineCauseReason"`
	Idle               bool   `json:"idle"`
	NumExecutors       int    `json:"numExecutors"`
	AssignedLabels     []struct {
		Name string `json:"name"`
	} `json:"assignedLabels"`
	Executors       []rawExecutor  `json:"executors"`
	OneOffExecutors []rawExecutor  `json:"oneOffExecutors"`
	MonitorData     map[string]any `json:"monitorData"`
}

// NodeHealthResult reports executor availability against release gate thresholds.
type NodeHealthResult struct {
	Healthy          bool               `json:"healthy"`
	Label            string             `json:"label,omitempty"`
	MatchedNodes     int                `json:"matchedNodes"`
	OnlineNodes      int                `json:"onlineNodes"`
	OfflineNodes     int                `json:"offlineNodes"`
	TotalExecutors   int                `json:"totalExecutors"`
	FreeExecutors    int                `json:"freeExecutors"`
	MinOnlineNodes   int                `json:"minOnlineNodes"`
	MinFreeExecutors int                `json:"minFreeExecutors"`
	Nodes            []jenkins.NodeInfo `json:"nodes"`
}

// ListNodes retrieves all Jenkins build agents and executor slots.
func (s *Service) ListNodes(ctx context.Context) ([]jenkins.NodeInfo, *jenkins.APIError) {
	var resp struct {
		Computer []rawComputer `json:"computer"`
	}
	if _, err := s.client.GetJSON(ctx, "/computer/api/json", map[string]string{"tree": computerTree}, &resp); err != nil {
		return nil, err
	}
	out := make([]jenkins.NodeInfo, 0, len(resp.Computer))
	for _, rc := range resp.Computer {
		labels := make([]string, 0, len(rc.AssignedLabels))
		for _, lb := range rc.AssignedLabels {
			if n := strings.TrimSpace(lb.Name); n != "" {
				labels = append(labels, n)
			}
		}
		execs := make([]jenkins.ExecutorSlot, 0, len(rc.Executors))
		busy := 0
		for _, ex := range rc.Executors {
			slot := normalizeExecutorSlot(ex, false)
			if !slot.Idle {
				busy++
			}
			execs = append(execs, slot)
		}
		oneOffs := make([]jenkins.ExecutorSlot, 0, len(rc.OneOffExecutors))
		for _, ex := range rc.OneOffExecutors {
			slot := normalizeExecutorSlot(ex, true)
			if !slot.Idle && (slot.BuildFullName != "" || slot.BuildDisplay != "") {
				oneOffs = append(oneOffs, slot)
			}
		}
		free := rc.NumExecutors - busy
		if free < 0 {
			free = 0
		}
		if rc.Offline {
			free = 0
		}

		nodeName := rc.DisplayName
		if strings.EqualFold(nodeName, "Built-In Node") || strings.EqualFold(nodeName, "master") {
			nodeName = "(built-in)"
		}

		arch, diskGB, freeMemMB := parseMonitorData(rc.MonitorData)
		out = append(out, jenkins.NodeInfo{
			DisplayName:        rc.DisplayName,
			NodeName:           nodeName,
			Description:        rc.Description,
			Offline:            rc.Offline,
			TemporarilyOffline: rc.TemporarilyOffline,
			OfflineCauseReason: rc.OfflineCauseReason,
			Idle:               rc.Idle,
			NumExecutors:       rc.NumExecutors,
			BusyExecutors:      busy,
			FreeExecutors:      free,
			Labels:             labels,
			Architecture:       arch,
			DiskSpaceGB:        diskGB,
			FreeMemoryMB:       freeMemMB,
			Executors:          execs,
			OneOffExecutors:    oneOffs,
		})
	}
	return out, nil
}

// CheckNodeHealth evaluates whether online nodes and free executors match release gates.
func (s *Service) CheckNodeHealth(ctx context.Context, label string, nodeNames []string, minOnlineNodes, minFreeExecutors int) (*NodeHealthResult, *jenkins.APIError) {
	all, err := s.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	if minOnlineNodes <= 0 {
		minOnlineNodes = 1
	}
	if minFreeExecutors < 0 {
		minFreeExecutors = 0
	}

	targetLabel := strings.ToLower(strings.TrimSpace(label))
	nameSet := map[string]bool{}
	for _, n := range nodeNames {
		if k := strings.ToLower(strings.TrimSpace(n)); k != "" {
			nameSet[k] = true
		}
	}

	matched := make([]jenkins.NodeInfo, 0, len(all))
	for _, n := range all {
		if len(nameSet) > 0 {
			if !nameSet[strings.ToLower(n.DisplayName)] && !nameSet[strings.ToLower(n.NodeName)] {
				continue
			}
		}
		if targetLabel != "" {
			found := false
			for _, lb := range n.Labels {
				if strings.EqualFold(lb, targetLabel) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		matched = append(matched, n)
	}

	res := &NodeHealthResult{
		Label:            strings.TrimSpace(label),
		MatchedNodes:     len(matched),
		MinOnlineNodes:   minOnlineNodes,
		MinFreeExecutors: minFreeExecutors,
		Nodes:            matched,
	}
	for _, n := range matched {
		if n.Offline {
			res.OfflineNodes++
		} else {
			res.OnlineNodes++
			res.TotalExecutors += n.NumExecutors
			res.FreeExecutors += n.FreeExecutors
		}
	}
	res.Healthy = res.OnlineNodes >= minOnlineNodes && res.FreeExecutors >= minFreeExecutors
	return res, nil
}

// ToggleNodeOffline marks a Jenkins node temporarily offline or brings it back online.
func (s *Service) ToggleNodeOffline(ctx context.Context, nodeName string, offline bool, offlineMessage string) (map[string]any, *jenkins.APIError) {
	name := strings.TrimSpace(nodeName)
	if name == "" {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "节点名称不能为空")
	}
	encodedName := encodeComputerName(name)
	path := fmt.Sprintf("/computer/%s/toggleOffline", encodedName)

	// Check current state to make the toggle idempotent for callers specifying desired state.
	nodes, err := s.ListNodes(ctx)
	if err == nil {
		for _, n := range nodes {
			if strings.EqualFold(n.DisplayName, name) || strings.EqualFold(n.NodeName, name) {
				if offline && n.TemporarilyOffline {
					return map[string]any{"success": true, "nodeName": name, "temporarilyOffline": true, "changed": false}, nil
				}
				if !offline && !n.TemporarilyOffline {
					return map[string]any{"success": true, "nodeName": name, "temporarilyOffline": false, "changed": false}, nil
				}
				break
			}
		}
	}

	form := url.Values{}
	if offline && strings.TrimSpace(offlineMessage) != "" {
		form.Set("offlineMessage", strings.TrimSpace(offlineMessage))
	}
	if _, _, apiErr := s.client.PostForm(ctx, path, form); apiErr != nil {
		return nil, apiErr
	}
	return map[string]any{
		"success":            true,
		"nodeName":           name,
		"temporarilyOffline": offline,
		"changed":            true,
	}, nil
}

func encodeComputerName(name string) string {
	switch strings.ToLower(name) {
	case "(built-in)", "built-in node":
		return "(built-in)"
	case "(master)", "master":
		return "(master)"
	default:
		return url.PathEscape(name)
	}
}

func normalizeExecutorSlot(ex rawExecutor, oneOff bool) jenkins.ExecutorSlot {
	slot := jenkins.ExecutorSlot{
		Number:   ex.Number,
		Idle:     ex.Idle,
		Progress: ex.Progress,
		OneOff:   oneOff,
	}
	if ex.CurrentExecutable != nil {
		slot.IsPart = strings.Contains(strings.ToLower(ex.CurrentExecutable.Class), "placeholderexecutable")
		slot.BuildNumber = ex.CurrentExecutable.Number
		slot.BuildDisplay = ex.CurrentExecutable.FullDisplayName
		slot.BuildURL = ex.CurrentExecutable.URL
		fullName, parsedNum := parseJobAndNumberFromBuildURL(ex.CurrentExecutable.URL)
		slot.BuildFullName = fullName
		if slot.BuildNumber <= 0 && parsedNum > 0 {
			slot.BuildNumber = parsedNum
		}
	}
	return slot
}

func parseJobAndNumberFromBuildURL(rawURL string) (string, int) {
	if rawURL == "" {
		return "", 0
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", 0
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	segs := make([]string, 0, 4)
	lastJobValIdx := -1
	for i := 0; i < len(parts)-1; i++ {
		if parts[i] == "job" && i+1 < len(parts) {
			if u, e := url.PathUnescape(parts[i+1]); e == nil {
				segs = append(segs, u)
			} else {
				segs = append(segs, parts[i+1])
			}
			lastJobValIdx = i + 1
			i++
		}
	}
	buildNum := 0
	if lastJobValIdx >= 0 && lastJobValIdx+1 < len(parts) {
		if n, err := strconv.Atoi(parts[lastJobValIdx+1]); err == nil && n > 0 {
			buildNum = n
		}
	}
	return strings.Join(segs, "/"), buildNum
}

func parseMonitorData(md map[string]any) (arch string, diskGB float64, freeMemMB int64) {
	if md == nil {
		return "", 0, 0
	}
	if v, ok := md["hudson.node_monitors.ArchitectureMonitor"].(string); ok {
		arch = v
	}
	if disk, ok := md["hudson.node_monitors.DiskSpaceMonitor"].(map[string]any); ok {
		if sz, ok := disk["size"].(float64); ok && sz > 0 {
			diskGB = math.Round((sz/(1024*1024*1024))*100) / 100
		}
	}
	if swap, ok := md["hudson.node_monitors.SwapSpaceMonitor"].(map[string]any); ok {
		if mem, ok := swap["availablePhysicalMemory"].(float64); ok && mem > 0 {
			freeMemMB = int64(mem / (1024 * 1024))
		}
	}
	return arch, diskGB, freeMemMB
}
