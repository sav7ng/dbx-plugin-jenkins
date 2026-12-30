package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

func TestGetJobStageViewAndStageLog(t *testing.T) {
	const secretTok = "StageLogSecretToken_776655"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/job/prod/job/app/wfapi/runs":
			_, _ = w.Write([]byte(`[
				{"id":"226","name":"#226","status":"IN_PROGRESS","startTimeMillis":1700000100000,"durationMillis":60000,"stages":[
					{"id":"6","name":"拉取","status":"SUCCESS","durationMillis":2000},
					{"id":"12","name":"编译","status":"IN_PROGRESS","durationMillis":58000}
				]},
				{"id":"225","name":"#225","status":"SUCCESS","startTimeMillis":1700000000000,"durationMillis":90000,"stages":[
					{"id":"6","name":"拉取","status":"SUCCESS","durationMillis":4000},
					{"id":"12","name":"编译","status":"SUCCESS","durationMillis":80000},
					{"id":"18","name":"回滚上一个版本","status":"NOT_EXECUTED","durationMillis":0}
				]}
			]`))
		case "/job/prod/job/app/api/json":
			_, _ = w.Write([]byte(`{"builds":[
				{"number":226,"estimatedDuration":120000,"changeSet":{"items":[]}},
				{"number":225,"estimatedDuration":100000,"changeSet":{"items":[{"commitId":"abcdef1234","msg":"fix: release","author":{"fullName":"alice"},"timestamp":1700000001000}]}}
			]}`))
		case "/job/prod/job/app/225/execution/node/12/wfapi/log":
			_, _ = w.Write([]byte(`{"nodeId":"12","nodeStatus":"SUCCESS","text":"compiling with ` + secretTok + ` ok","hasMore":false,"length":48}`))
		case "/job/freestyle/wfapi/runs":
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := jenkins.NewClient(jenkins.EndpointConfig{
		BaseURL:  srv.URL,
		Username: "ci-bot",
		APIToken: secretTok,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc := New(client)
	ctx := context.Background()

	// 1. Stage View union, averages, and commit enrichment
	sv, apiErr := svc.GetJobStageView(ctx, "prod/app", 10)
	if apiErr != nil {
		t.Fatalf("GetJobStageView error: %v", apiErr)
	}
	if !sv.Supported {
		t.Fatal("expected Supported=true")
	}
	if len(sv.StageNames) != 3 || sv.StageNames[0] != "拉取" || sv.StageNames[1] != "编译" || sv.StageNames[2] != "回滚上一个版本" {
		t.Fatalf("unexpected stageNames union: %+v", sv.StageNames)
	}
	if sv.AverageStageTimes["拉取"] != 3000 || sv.AverageStageTimes["编译"] != 80000 || sv.AverageFullRunTimeMs != 90000 {
		t.Fatalf("unexpected averages: stage=%+v full=%d", sv.AverageStageTimes, sv.AverageFullRunTimeMs)
	}
	if sv.Runs[0].EstimatedDurationMillis != 120000 || sv.Runs[0].CommitCount != 0 {
		t.Fatalf("unexpected run 226 enrichment: %+v", sv.Runs[0])
	}
	if sv.Runs[1].CommitCount != 1 || sv.Runs[1].Commits[0].Author != "alice" {
		t.Fatalf("unexpected run 225 enrichment: %+v", sv.Runs[1])
	}

	// 2. Stage Log redaction
	lg, apiErr := svc.GetStageLog(ctx, "prod/app", 225, "12")
	if apiErr != nil {
		t.Fatalf("GetStageLog error: %v", apiErr)
	}
	if !lg.Supported || strings.Contains(lg.Text, secretTok) || !strings.Contains(lg.Text, "***") {
		t.Fatalf("expected redacted stage log, got: %+v", lg)
	}

	// 3. Stage ID traversal blocked
	if _, err := svc.GetStageLog(ctx, "prod/app", 225, "../secret"); err == nil {
		t.Fatal("expected invalid stageId to be rejected")
	}

	// 4. Graceful fallback for non-Pipeline / 404
	fs, apiErr := svc.GetJobStageView(ctx, "freestyle", 10)
	if apiErr != nil || fs.Supported {
		t.Fatalf("expected graceful unsupported fallback, got fs=%+v err=%v", fs, apiErr)
	}
}
