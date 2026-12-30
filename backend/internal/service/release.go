package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

const (
	defaultWaitTimeoutSecs = 300
	maxWaitTimeoutSecs     = 600
	defaultPollIntervalMs  = 2500
	minPollIntervalMs      = 200
	defaultTailLines       = 60
	maxTailLines           = 300
	maxBatchConcurrency    = 5
)

type ReadinessCheck struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type ReleaseReadinessResult struct {
	Ready        bool              `json:"ready"`
	CheckedAt    string            `json:"checkedAt"`
	QuietingDown bool              `json:"quietingDown"`
	Checks       []ReadinessCheck  `json:"checks"`
	Blockers     []string          `json:"blockers"`
	NodeHealth   *NodeHealthResult `json:"nodeHealth,omitempty"`
}

type TriggerAndWaitInput struct {
	FullName       string            `json:"fullName"`
	Parameters     map[string]string `json:"parameters"`
	TimeoutSecs    int               `json:"timeoutSecs"`
	PollIntervalMs int               `json:"pollIntervalMs"`
	TailLines      int               `json:"tailLines"`
}

type TriggerAndWaitResult struct {
	FullName    string                    `json:"fullName"`
	QueueID     int64                     `json:"queueId"`
	BuildNumber int                       `json:"buildNumber"`
	Result      string                    `json:"result"` // SUCCESS | FAILURE | UNSTABLE | ABORTED | CANCELLED | TIMEOUT
	DurationMs  int64                     `json:"durationMs"`
	URL         string                    `json:"url,omitempty"`
	Stages      []jenkins.PipelineStage   `json:"stages,omitempty"`
	Artifacts   []jenkins.BuildArtifact   `json:"artifacts,omitempty"`
	LogTail     string                    `json:"logTail,omitempty"`
	Error       string                    `json:"error,omitempty"`
}

type BatchBuildItem struct {
	FullName   string            `json:"fullName"`
	Parameters map[string]string `json:"parameters"`
}

type BatchTriggerInput struct {
	Items             []BatchBuildItem `json:"items"`
	Parallel          bool             `json:"parallel"`
	WaitForCompletion bool             `json:"waitForCompletion"`
	FailFast          bool             `json:"failFast"`
	TimeoutSecs       int              `json:"timeoutSecs"`
	PollIntervalMs    int              `json:"pollIntervalMs"`
	TailLines         int              `json:"tailLines"`
}

type BatchTriggerResult struct {
	Total     int                    `json:"total"`
	Triggered int                    `json:"triggered"`
	Succeeded int                    `json:"succeeded"`
	Failed    int                    `json:"failed"`
	Aborted   int                    `json:"aborted"`
	TimedOut  int                    `json:"timedOut"`
	Results   []TriggerAndWaitResult `json:"results"`
}

// GetReleaseReadiness performs an atomic pre-release gate checking controller
// quietingDown status, buildability of every target job, and executor health.
func (s *Service) GetReleaseReadiness(
	ctx context.Context,
	jobs []string,
	requiredLabel string,
	minOnlineNodes, minFreeExecutors int,
) (*ReleaseReadinessResult, *jenkins.APIError) {
	res := &ReleaseReadinessResult{
		Ready:     true,
		CheckedAt: time.Now().Format(time.RFC3339),
		Checks:    make([]ReadinessCheck, 0, len(jobs)+2),
		Blockers:  make([]string, 0),
	}

	info, err := s.client.ProbeController(ctx)
	if err != nil {
		res.Ready = false
		msg := "无法读取 Jenkins 控制器状态：" + err.Error()
		res.Checks = append(res.Checks, ReadinessCheck{Name: "controller", Passed: false, Message: msg})
		res.Blockers = append(res.Blockers, msg)
	} else {
		res.QuietingDown = info.QuietingDown
		if info.QuietingDown {
			res.Ready = false
			msg := "Jenkins 正处于维护/准备停机模式 (quietingDown=true)"
			res.Checks = append(res.Checks, ReadinessCheck{Name: "controller", Passed: false, Message: msg})
			res.Blockers = append(res.Blockers, msg)
		} else {
			res.Checks = append(res.Checks, ReadinessCheck{Name: "controller", Passed: true, Message: fmt.Sprintf("控制器正常 (%s)", firstNonEmpty(info.JenkinsVersion, "Jenkins"))})
		}
	}

	for _, rawName := range jobs {
		name := strings.Trim(strings.TrimSpace(rawName), "/")
		if name == "" {
			continue
		}
		detail, jErr := s.GetJob(ctx, name)
		if jErr != nil {
			res.Ready = false
			msg := fmt.Sprintf("任务 %s 无法访问或不存在：%s", name, jErr.Error())
			res.Checks = append(res.Checks, ReadinessCheck{Name: "job:" + name, Passed: false, Message: msg})
			res.Blockers = append(res.Blockers, msg)
			continue
		}
		if detail.Disabled || !detail.Buildable {
			res.Ready = false
			msg := fmt.Sprintf("任务 %s 当前不可构建 (disabled=%v, buildable=%v)", name, detail.Disabled, detail.Buildable)
			res.Checks = append(res.Checks, ReadinessCheck{Name: "job:" + name, Passed: false, Message: msg})
			res.Blockers = append(res.Blockers, msg)
			continue
		}
		res.Checks = append(res.Checks, ReadinessCheck{Name: "job:" + name, Passed: true, Message: fmt.Sprintf("任务 %s 就绪", name)})
	}

	if strings.TrimSpace(requiredLabel) != "" || minOnlineNodes > 0 || minFreeExecutors > 0 {
		health, hErr := s.CheckNodeHealth(ctx, requiredLabel, nil, minOnlineNodes, minFreeExecutors)
		if hErr != nil {
			res.Ready = false
			msg := "检查节点健康度失败：" + hErr.Error()
			res.Checks = append(res.Checks, ReadinessCheck{Name: "nodes", Passed: false, Message: msg})
			res.Blockers = append(res.Blockers, msg)
		} else {
			res.NodeHealth = health
			if !health.Healthy {
				res.Ready = false
				msg := fmt.Sprintf("节点健康门禁未通过（在线 %d/%d，空闲执行器 %d/%d）", health.OnlineNodes, health.MinOnlineNodes, health.FreeExecutors, health.MinFreeExecutors)
				res.Checks = append(res.Checks, ReadinessCheck{Name: "nodes", Passed: false, Message: msg})
				res.Blockers = append(res.Blockers, msg)
			} else {
				res.Checks = append(res.Checks, ReadinessCheck{Name: "nodes", Passed: true, Message: fmt.Sprintf("节点健康（在线 %d，空闲执行器 %d）", health.OnlineNodes, health.FreeExecutors)})
			}
		}
	}

	return res, nil
}

// TriggerBuildAndWait triggers a job, polls its queue item until assigned a build
// number, waits until build completion (up to 600s), and returns stages, artifacts,
// and a redacted console log tail.
func (s *Service) TriggerBuildAndWait(ctx context.Context, in TriggerAndWaitInput) (*TriggerAndWaitResult, *jenkins.APIError) {
	fullName := strings.Trim(strings.TrimSpace(in.FullName), "/")
	if fullName == "" {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "任务 fullName 不能为空")
	}

	timeoutSecs := in.TimeoutSecs
	if timeoutSecs <= 0 {
		timeoutSecs = defaultWaitTimeoutSecs
	}
	if timeoutSecs > maxWaitTimeoutSecs {
		timeoutSecs = maxWaitTimeoutSecs
	}
	pollMs := in.PollIntervalMs
	if pollMs <= 0 {
		pollMs = defaultPollIntervalMs
	}
	if pollMs < minPollIntervalMs {
		pollMs = minPollIntervalMs
	}
	tailLines := in.TailLines
	if tailLines <= 0 {
		tailLines = defaultTailLines
	}
	if tailLines > maxTailLines {
		tailLines = maxTailLines
	}

	trig, err := s.TriggerBuild(ctx, fullName, in.Parameters)
	if err != nil {
		return nil, err
	}

	out := &TriggerAndWaitResult{
		FullName: fullName,
		QueueID:  trig.QueueID,
		Result:   "QUEUED",
	}

	waitCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSecs)*time.Second)
	defer cancel()
	interval := time.Duration(pollMs) * time.Millisecond

	// Phase 1: resolve queue item -> executable.number
	if out.QueueID > 0 {
		for {
			qi, qErr := s.GetQueueItem(waitCtx, out.QueueID)
			if qErr == nil {
				if qi.Cancelled {
					out.Result = "CANCELLED"
					return out, nil
				}
				if qi.BuildNumber > 0 {
					out.BuildNumber = qi.BuildNumber
					break
				}
			}
			select {
			case <-waitCtx.Done():
				out.Result = "TIMEOUT"
				out.Error = "等待构建离开队列超时"
				return out, nil
			case <-time.After(interval):
			}
		}
	} else {
		// Fallback when controller omitted Location header: wait for latest build number.
		detail, dErr := s.GetJob(waitCtx, fullName)
		if dErr == nil && len(detail.Builds) > 0 {
			out.BuildNumber = detail.Builds[0].Number
		} else {
			out.Result = "TRIGGERED"
			return out, nil
		}
	}

	// Phase 2: poll build until !building
	for {
		bd, bErr := s.GetBuild(waitCtx, fullName, out.BuildNumber)
		if bErr == nil {
			out.URL = bd.URL
			out.DurationMs = bd.Duration
			if !bd.Building {
				out.Result = bd.Result
				out.Artifacts = bd.Artifacts
				break
			}
		}
		select {
		case <-waitCtx.Done():
			out.Result = "TIMEOUT"
			out.Error = "等待构建完成超时"
			break
		case <-time.After(interval):
		}
		if waitCtx.Err() != nil {
			break
		}
	}

	// Best-effort enrichment: Pipeline stages & redacted log tail
	if stages, sErr := s.GetBuildStages(ctx, fullName, out.BuildNumber); sErr == nil && stages.Supported {
		out.Stages = stages.Stages
	}
	if chunk, lErr := s.GetBuildLog(ctx, fullName, out.BuildNumber, 0, 256*1024); lErr == nil {
		out.LogTail = lastNLines(chunk.Text, tailLines)
	}
	return out, nil
}

// BatchTriggerBuilds triggers multiple builds sequentially (with failFast) or
// concurrently (capped at 5 workers) for release wave orchestration.
func (s *Service) BatchTriggerBuilds(ctx context.Context, in BatchTriggerInput) (*BatchTriggerResult, *jenkins.APIError) {
	if len(in.Items) == 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "items 不能为空")
	}
	res := &BatchTriggerResult{
		Total:   len(in.Items),
		Results: make([]TriggerAndWaitResult, len(in.Items)),
	}

	runOne := func(item BatchBuildItem) TriggerAndWaitResult {
		if !in.WaitForCompletion {
			trig, err := s.TriggerBuild(ctx, item.FullName, item.Parameters)
			if err != nil {
				return TriggerAndWaitResult{
					FullName: item.FullName,
					Result:   "FAILURE",
					Error:    err.Error(),
				}
			}
			return TriggerAndWaitResult{
				FullName: trig.FullName,
				QueueID:  trig.QueueID,
				Result:   "QUEUED",
			}
		}
		r, err := s.TriggerBuildAndWait(ctx, TriggerAndWaitInput{
			FullName:       item.FullName,
			Parameters:     item.Parameters,
			TimeoutSecs:    in.TimeoutSecs,
			PollIntervalMs: in.PollIntervalMs,
			TailLines:      in.TailLines,
		})
		if err != nil {
			return TriggerAndWaitResult{
				FullName: item.FullName,
				Result:   "FAILURE",
				Error:    err.Error(),
			}
		}
		return *r
	}

	if in.Parallel && len(in.Items) > 1 {
		sem := make(chan struct{}, maxBatchConcurrency)
		var wg sync.WaitGroup
		for i, item := range in.Items {
			wg.Add(1)
			go func(idx int, it BatchBuildItem) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				res.Results[idx] = runOne(it)
			}(i, item)
		}
		wg.Wait()
	} else {
		aborted := false
		for i, item := range in.Items {
			if aborted {
				res.Results[i] = TriggerAndWaitResult{
					FullName: item.FullName,
					Result:   "ABORTED",
					Error:    "因前序任务失败且启用 failFast，已跳过",
				}
				continue
			}
			r := runOne(item)
			res.Results[i] = r
			if in.FailFast && (r.Result == "FAILURE" || r.Result == "TIMEOUT" || r.Result == "CANCELLED") {
				aborted = true
			}
		}
	}

	for _, r := range res.Results {
		if r.QueueID > 0 || r.BuildNumber > 0 || r.Result == "QUEUED" || r.Result == "SUCCESS" {
			res.Triggered++
		}
		switch r.Result {
		case "SUCCESS":
			res.Succeeded++
		case "FAILURE":
			res.Failed++
		case "ABORTED", "CANCELLED":
			res.Aborted++
		case "TIMEOUT":
			res.TimedOut++
		}
	}
	return res, nil
}

func lastNLines(text string, n int) string {
	if text == "" || n <= 0 {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}
