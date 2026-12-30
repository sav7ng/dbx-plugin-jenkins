package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

// DashboardOverview aggregates cluster KPIs, jobs, nodes, and queue state.
// Sub-query failures (e.g. RBAC restrictions) are collected in PartialErrors.
type DashboardOverview struct {
	Controller    jenkins.ControllerInfo `json:"controller"`
	Views         []jenkins.ViewSummary  `json:"views"`
	JobCounts     JobStatusCounts        `json:"jobCounts"`
	NodeCounts    NodeStatusCounts       `json:"nodeCounts"`
	QueueCount    int                    `json:"queueCount"`
	QueueItems    []jenkins.QueueItem    `json:"queueItems"`
	Nodes         []jenkins.NodeInfo     `json:"nodes"`
	RunningBuilds []RunningBuildRef      `json:"runningBuilds"`
	RecentFailed  []jenkins.JobSummary   `json:"recentFailed"`
	PartialErrors []string               `json:"partialErrors,omitempty"`
}

type JobStatusCounts struct {
	Total    int `json:"total"`
	Success  int `json:"success"`
	Failure  int `json:"failure"`
	Unstable int `json:"unstable"`
	Aborted  int `json:"aborted"`
	Building int `json:"building"`
	Disabled int `json:"disabled"`
	NotBuilt int `json:"notBuilt"`
	Folders  int `json:"folders"`
}

type NodeStatusCounts struct {
	TotalNodes     int `json:"totalNodes"`
	OnlineNodes    int `json:"onlineNodes"`
	OfflineNodes   int `json:"offlineNodes"`
	TempOffline    int `json:"tempOffline"`
	TotalExecutors int `json:"totalExecutors"`
	BusyExecutors  int `json:"busyExecutors"`
	FreeExecutors  int `json:"freeExecutors"`
}

type RunningBuildRef struct {
	NodeName      string `json:"nodeName"`
	ExecutorNum   int    `json:"executorNum"`
	BuildFullName string `json:"buildFullName"`
	BuildNumber   int    `json:"buildNumber"`
	BuildDisplay  string `json:"buildDisplay"`
	BuildURL      string `json:"buildUrl,omitempty"`
	Progress      int    `json:"progress"`
}

// Overview fetches controller summary, views, root jobs, nodes, and queue concurrently.
func (s *Service) Overview(ctx context.Context) (*DashboardOverview, *jenkins.APIError) {
	out := &DashboardOverview{
		Views:         []jenkins.ViewSummary{},
		QueueItems:    []jenkins.QueueItem{},
		Nodes:         []jenkins.NodeInfo{},
		RunningBuilds: []RunningBuildRef{},
		RecentFailed:  []jenkins.JobSummary{},
	}

	var mu sync.Mutex
	addPartial := func(scope string, err *jenkins.APIError) {
		if err == nil {
			return
		}
		mu.Lock()
		out.PartialErrors = append(out.PartialErrors, scope+": "+err.Error())
		mu.Unlock()
	}

	var wg sync.WaitGroup
	wg.Add(5)

	go func() {
		defer wg.Done()
		info, err := s.client.ProbeController(ctx)
		if err != nil {
			addPartial("controller", err)
			return
		}
		mu.Lock()
		out.Controller = info
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		views, err := s.ListViews(ctx)
		if err != nil {
			addPartial("views", err)
			return
		}
		mu.Lock()
		out.Views = views
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		res, err := s.ListJobs(ctx, JobFilter{Recursive: true, MaxDepth: 2})
		if err != nil {
			addPartial("jobs", err)
			return
		}
		counts := JobStatusCounts{}
		failed := make([]jenkins.JobSummary, 0, 8)
		for _, j := range res.Items {
			if j.Kind == "folder" || j.Kind == "multibranch" {
				counts.Folders++
				continue
			}
			counts.Total++
			switch j.Status {
			case "SUCCESS":
				counts.Success++
			case "FAILURE":
				counts.Failure++
				if len(failed) < 8 {
					failed = append(failed, j)
				}
			case "UNSTABLE":
				counts.Unstable++
				if len(failed) < 8 {
					failed = append(failed, j)
				}
			case "ABORTED":
				counts.Aborted++
			case "BUILDING":
				counts.Building++
			case "DISABLED":
				counts.Disabled++
			default:
				counts.NotBuilt++
			}
		}
		mu.Lock()
		out.JobCounts = counts
		out.RecentFailed = failed
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		nodes, err := s.ListNodes(ctx)
		if err != nil {
			addPartial("nodes", err)
			return
		}
		nc := NodeStatusCounts{TotalNodes: len(nodes)}
		running := make([]RunningBuildRef, 0, 12)
		seenRunning := map[string]bool{}
		appendRunning := func(nodeName string, ex jenkins.ExecutorSlot) {
			if ex.Idle || (ex.BuildFullName == "" && ex.BuildDisplay == "") {
				return
			}
			key := fmt.Sprintf("%s|%s|%d|%d", nodeName, ex.BuildFullName, ex.BuildNumber, ex.Number)
			if ex.BuildFullName != "" && ex.BuildNumber > 0 {
				key = fmt.Sprintf("%s|%s#%d", nodeName, ex.BuildFullName, ex.BuildNumber)
			}
			if seenRunning[key] {
				return
			}
			seenRunning[key] = true
			running = append(running, RunningBuildRef{
				NodeName:      nodeName,
				ExecutorNum:   ex.Number,
				BuildFullName: ex.BuildFullName,
				BuildNumber:   ex.BuildNumber,
				BuildDisplay:  ex.BuildDisplay,
				BuildURL:      ex.BuildURL,
				Progress:      ex.Progress,
			})
		}
		for _, n := range nodes {
			if n.Offline {
				nc.OfflineNodes++
				if n.TemporarilyOffline {
					nc.TempOffline++
				}
			} else {
				nc.OnlineNodes++
			}
			nc.TotalExecutors += n.NumExecutors
			nc.BusyExecutors += n.BusyExecutors
			nc.FreeExecutors += n.FreeExecutors
			for _, ex := range n.OneOffExecutors {
				appendRunning(n.DisplayName, ex)
			}
			for _, ex := range n.Executors {
				appendRunning(n.DisplayName, ex)
			}
		}
		mu.Lock()
		out.Nodes = nodes
		out.NodeCounts = nc
		out.RunningBuilds = running
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		items, err := s.ListQueue(ctx)
		if err != nil {
			addPartial("queue", err)
			return
		}
		mu.Lock()
		out.QueueItems = items
		out.QueueCount = len(items)
		mu.Unlock()
	}()

	wg.Wait()
	return out, nil
}
